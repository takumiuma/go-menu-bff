package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// MenuClient はgo-menu APIへのHTTPクライアント
type MenuClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewMenuClient は新しいMenuClientを作成します
func NewMenuClient(baseURL string) *MenuClient {
	return &MenuClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// ===========================================
// レスポンス型（go-menu APIからのレスポンス）
// ===========================================

// Menu go-menu APIからのメニュー情報
type Menu struct {
	MenuID      uint   `json:"menu_id"`
	MenuName    string `json:"menu_name"`
	GenreIDs    []uint `json:"genre_ids"`
	CategoryIDs []uint `json:"category_ids"`
}

// MenusResponse メニュー一覧レスポンス
type MenusResponse struct {
	Menus []Menu `json:"menus"`
}

// MenuResponse 単一メニューレスポンス
type MenuResponse struct {
	Menu Menu `json:"menu"`
}

// Favorite go-menu APIからのお気に入り情報
type Favorite struct {
	FavoriteID uint      `json:"favorite_id"`
	MenuID     uint      `json:"menu_id"`
	UserID     uint      `json:"user_id"`
	CreatedAt  time.Time `json:"created_at"`
}

// FavoritesResponse お気に入り一覧レスポンス
type FavoritesResponse struct {
	Favorites []Favorite `json:"favorites"`
}

// FavoriteResponse 単一お気に入りレスポンス
type FavoriteResponse struct {
	Favorite Favorite `json:"favorite"`
}

// User go-menu APIからのユーザー情報
type User struct {
	UserID    uint      `json:"user_id"`
	Auth0Sub  string    `json:"auth0_sub"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserResponse ユーザーレスポンス
type UserResponse struct {
	User User `json:"user"`
}

// ===========================================
// リクエスト型
// ===========================================

// CreateMenuRequest メニュー作成リクエスト
type CreateMenuRequest struct {
	MenuName    string `json:"menu_name"`
	GenreIDs    []int  `json:"genre_ids"`
	CategoryIDs []int  `json:"category_ids"`
}

// UpdateMenuRequest メニュー更新リクエスト
type UpdateMenuRequest struct {
	MenuName    string `json:"menu_name"`
	GenreIDs    []int  `json:"genre_ids"`
	CategoryIDs []int  `json:"category_ids"`
}

// UpdateGenreRelationsRequest ジャンル関連更新リクエスト
type UpdateGenreRelationsRequest struct {
	GenreIDs []int `json:"genre_ids"`
}

// UpdateCategoryRelationsRequest カテゴリ関連更新リクエスト
type UpdateCategoryRelationsRequest struct {
	CategoryIDs []int `json:"category_ids"`
}

// AddFavoriteRequest お気に入り追加リクエスト
type AddFavoriteRequest struct {
	MenuID int `json:"menu_id"`
}

// CreateUserRequest ユーザー作成リクエスト
type CreateUserRequest struct {
	Auth0Sub string `json:"auth0Sub"`
}

// ===========================================
// API メソッド
// ===========================================

// GetMenus メニュー一覧を取得
func (c *MenuClient) GetMenus() (*MenusResponse, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/v1/menus")
	if err != nil {
		return nil, fmt.Errorf("failed to get menus: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get menus: status=%d, body=%s", resp.StatusCode, string(body))
	}

	var result MenusResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// GetMenu 単一メニューを取得（注：go-menu APIにはこのエンドポイントがない可能性あり）
func (c *MenuClient) GetMenu(menuID string) (*Menu, error) {
	menus, err := c.GetMenus()
	if err != nil {
		return nil, err
	}

	for _, menu := range menus.Menus {
		if fmt.Sprint(menu.MenuID) == menuID {
			return &menu, nil
		}
	}

	return nil, fmt.Errorf("menu not found: %s", menuID)
}

// CreateMenu メニューを作成
func (c *MenuClient) CreateMenu(req CreateMenuRequest) (*MenuResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/v1/menus", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create menu: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to create menu: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	var result MenuResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// UpdateMenu メニューを更新
func (c *MenuClient) UpdateMenu(menuID string, req UpdateMenuRequest) (*MenuResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest(http.MethodPut, c.baseURL+"/v1/menus/"+menuID, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to update menu: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to update menu: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	var result MenuResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// DeleteMenu メニューを削除
func (c *MenuClient) DeleteMenu(menuID string) error {
	httpReq, err := http.NewRequest(http.MethodDelete, c.baseURL+"/v1/menus/"+menuID, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to delete menu: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete menu: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	return nil
}

// UpdateGenreRelations ジャンル関連を更新
func (c *MenuClient) UpdateGenreRelations(menuID string, req UpdateGenreRelationsRequest) (*MenuResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest(http.MethodPatch, c.baseURL+"/v1/menus/"+menuID+"/genres", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to update genre relations: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to update genre relations: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	var result MenuResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// UpdateCategoryRelations カテゴリ関連を更新
func (c *MenuClient) UpdateCategoryRelations(menuID string, req UpdateCategoryRelationsRequest) (*MenuResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest(http.MethodPatch, c.baseURL+"/v1/menus/"+menuID+"/categories", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to update category relations: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to update category relations: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	var result MenuResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// GetFavorites お気に入り一覧を取得
func (c *MenuClient) GetFavorites(authToken string) (*FavoritesResponse, error) {
	httpReq, err := http.NewRequest(http.MethodGet, c.baseURL+"/v1/favorites", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Authorization", authToken)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to get favorites: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get favorites: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	var result FavoritesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// AddFavorite お気に入りを追加
func (c *MenuClient) AddFavorite(authToken string, req AddFavoriteRequest) (*FavoriteResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest(http.MethodPost, c.baseURL+"/v1/favorites", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", authToken)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to add favorite: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to add favorite: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	var result FavoriteResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// RemoveFavorite お気に入りを削除
func (c *MenuClient) RemoveFavorite(authToken string, favoriteID string) error {
	httpReq, err := http.NewRequest(http.MethodDelete, c.baseURL+"/v1/favorites/"+favoriteID, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Authorization", authToken)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to remove favorite: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to remove favorite: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	return nil
}

// CreateUser ユーザーを作成または取得
func (c *MenuClient) CreateUser(req CreateUserRequest) (*UserResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/v1/users", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to create user: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	var result UserResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}
