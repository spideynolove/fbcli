package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/oauth2"

	"github.com/spideynolove/fbcli/internal/keyring"
)

const refreshThreshold = 7 * 24 * time.Hour
const defaultExchangeURL = "https://graph.facebook.com/oauth/access_token"
const defaultPagesEndpoint = "https://graph.facebook.com/v21.0/me/accounts"

type FacebookTokenSource struct {
	clientID        string
	clientSecret    string
	token           *oauth2.Token
	store           keyring.Store
	account         string
	httpClient      *http.Client
	ExchangeEndpoint string
}

func NewFacebookTokenSource(clientID, clientSecret string, token *oauth2.Token, store keyring.Store, account string) *FacebookTokenSource {
	return &FacebookTokenSource{
		clientID:         clientID,
		clientSecret:     clientSecret,
		token:            token,
		store:            store,
		account:          account,
		httpClient:       &http.Client{Timeout: 30 * time.Second},
		ExchangeEndpoint: defaultExchangeURL,
	}
}

func (f *FacebookTokenSource) Token() (*oauth2.Token, error) {
	if f.token.Expiry.Sub(time.Now()) > refreshThreshold {
		return f.token, nil
	}

	newToken, err := f.exchangeToken()
	if err != nil {
		if f.token.Valid() {
			return f.token, nil
		}
		return nil, fmt.Errorf("token expired and refresh failed: %w", err)
	}

	f.token = newToken

	if err := f.store.SetUserToken(f.account, newToken.AccessToken); err != nil {
		return nil, fmt.Errorf("storing refreshed token: %w", err)
	}

	meta := TokenMetadata{
		UserID:    newToken.AccessToken,
		Scopes:    []string{},
		ExpiresAt: newToken.Expiry,
		AppID:     f.clientID,
	}
	metaJSON, _ := json.Marshal(meta)
	f.store.SetTokenMeta(f.account, string(metaJSON))

	return newToken, nil
}

func (f *FacebookTokenSource) exchangeToken() (*oauth2.Token, error) {
	exchangeURL := f.ExchangeEndpoint
	params := url.Values{
		"grant_type":        {"fb_exchange_token"},
		"client_id":         {f.clientID},
		"client_secret":     {f.clientSecret},
		"fb_exchange_token": {f.token.AccessToken},
	}

	fullURL := fmt.Sprintf("%s?%s", exchangeURL, params.Encode())

	resp, err := f.httpClient.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("calling exchange endpoint: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("exchange endpoint returned status %d", resp.StatusCode)
	}

	var result struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int64  `json:"expires_in"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding exchange response: %w", err)
	}

	if result.AccessToken == "" {
		return nil, fmt.Errorf("exchange response missing access_token")
	}

	return &oauth2.Token{
		AccessToken: result.AccessToken,
		TokenType:   result.TokenType,
		Expiry:      time.Now().Add(time.Duration(result.ExpiresIn) * time.Second),
	}, nil
}

func (c *OAuthFlowConfig) FetchAndStorePages(ctx context.Context, account string) ([]Page, error) {
	userToken, err := c.store.GetUserToken(account)
	if err != nil {
		return nil, fmt.Errorf("getting user token: %w", err)
	}

	pagesURL := c.PagesEndpoint
	if pagesURL == "" {
		pagesURL = defaultPagesEndpoint
	}

	fullURL := fmt.Sprintf("%s?access_token=%s&fields=id,name,category,access_token,tasks",
		pagesURL, url.QueryEscape(userToken))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating pages request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling pages endpoint: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pages endpoint returned status %d", resp.StatusCode)
	}

	var pagesResp PagesResponse
	if err := json.NewDecoder(resp.Body).Decode(&pagesResp); err != nil {
		return nil, fmt.Errorf("decoding pages response: %w", err)
	}

	for _, page := range pagesResp.Data {
		if err := c.store.SetPageToken(account, page.ID, page.AccessToken); err != nil {
			return nil, fmt.Errorf("storing page token for %s: %w", page.ID, err)
		}
	}

	return pagesResp.Data, nil
}

func (c *OAuthFlowConfig) GetTokenStatus(ctx context.Context, account string) (*TokenStatus, error) {
	token, err := c.store.GetUserToken(account)
	if err != nil {
		return nil, fmt.Errorf("getting user token: %w", err)
	}

	appAccessToken := fmt.Sprintf("%s|%s", c.ClientID, c.ClientSecret)
	debugURL := fmt.Sprintf("%s?input_token=%s&access_token=%s",
		c.DebugEndpoint, url.QueryEscape(token), url.QueryEscape(appAccessToken))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, debugURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating debug_token request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling debug_token: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Data struct {
			IsValid   bool     `json:"is_valid"`
			ExpiresAt int64    `json:"expires_at"`
			Scopes    []string `json:"scopes"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding debug_token response: %w", err)
	}

	expiresAt := time.Unix(result.Data.ExpiresAt, 0)
	hoursUntilExpiry := time.Until(expiresAt).Hours()
	expiresInDays := int64(hoursUntilExpiry / 24)

	status := &TokenStatus{
		IsValid:       result.Data.IsValid,
		ExpiresAt:     expiresAt,
		Scopes:        result.Data.Scopes,
		ExpiresInDays: expiresInDays,
	}

	if result.Data.IsValid {
		status.RequiresRefresh = expiresInDays < 7
	}

	return status, nil
}
