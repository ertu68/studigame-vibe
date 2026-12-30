package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"studigame/internal/web"
)

// ShopSection is one table in the shop.
type ShopSection struct {
	Title string
	Items []ShopRow
}

// ShopRow is an item with what it does and whether the player has it.
type ShopRow struct {
	ShopItem
	Effect string
	Owned  bool
}

// effectText says in plain words what an item does.
func effectText(i ShopItem) string {
	switch i.EffectType {
	case "passive_income":
		return web.FormatCents(i.EffectValue) + " pro Stunde"
	case "container_bonus":
		return "Behälter fasst " + web.FormatCents(i.EffectValue) + " mehr"
	case "mood_bonus":
		return fmt.Sprintf("Schichten kosten %d %% weniger Laune", i.EffectValue)
	case "study_bonus":
		return fmt.Sprintf("%d %% mehr ECTS", i.EffectValue)
	default:
		return ""
	}
}

// Shop lists everything there is to buy.
func (d *Deps) Shop(char Character, w http.ResponseWriter, r *http.Request) {
	d.render(w, r, char, "shop.html", func(data map[string]any) error {
		items, err := GetAllShopItems(d.DB)
		if err != nil {
			return err
		}
		mine, err := GetCharacterItems(d.DB, char.ID)
		if err != nil {
			return err
		}
		owned := make(map[int]int, len(mine))
		for _, i := range mine {
			owned[i.ItemID] = i.Quantity
		}
		sections := []ShopSection{{Title: "Ausrüstung"}, {Title: "Instrumente"}, {Title: "Wohnen"}}
		index := map[string]int{"equipment": 0, "instrument": 1, "housing": 2}
		for _, i := range items {
			s := &sections[index[i.Category]]
			s.Items = append(s.Items, ShopRow{i, effectText(i), owned[i.ID] >= i.MaxQuantity})
		}
		data["Sections"] = sections
		return nil
	})
}

// Purchase buys one item.
func (d *Deps) Purchase(char Character, w http.ResponseWriter, r *http.Request) {
	itemID, _ := strconv.Atoi(r.FormValue("item_id")) // 0 is no item
	_, err := PurchaseItem(d.DB, char, itemID)
	switch {
	case errors.Is(err, ErrNotEnoughMoney):
		d.back(w, r, char, "/shop", "Dafür reicht das Geld nicht.")
	case errors.Is(err, ErrItemNotFound):
		d.back(w, r, char, "/shop", "Das führen wir nicht.")
	case errors.Is(err, ErrCannotPurchase):
		d.back(w, r, char, "/shop", "Das hast du schon.")
	case err != nil:
		d.fail(w, r, err)
	default:
		d.back(w, r, char, "/shop", "Gekauft. Umtausch ausgeschlossen.")
	}
}
