package models

import (
	"encoding/json"
	"testing"
)

func TestCustomsItemInput_OmitsEmptyExportClassification(t *testing.T) {
	for _, classification := range []string{"EAR99", "5A992", ""} {
		t.Run(classification, func(t *testing.T) {
			input := CustomsItemInput{Description: "Graded Cards", ECCNEAR99: classification}
			data, err := json.Marshal(input)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatal(err)
			}
			value, exists := fields["eccn_ear99"]
			if classification == "" {
				if exists {
					t.Error("empty export classification must be omitted")
				}
				return
			}
			if string(value) != `"`+classification+`"` {
				t.Errorf("eccn_ear99 = %s; want %q", value, classification)
			}
		})
	}
}

func TestCustomsItem_DecodesExportClassification(t *testing.T) {
	var item CustomsItem
	err := json.Unmarshal([]byte(`{"object_id":"item-1","description":"Graded Cards","eccn_ear99":"EAR99"}`), &item)
	if err != nil {
		t.Fatal(err)
	}
	if item.ECCNEAR99 != "EAR99" {
		t.Errorf("ECCNEAR99 = %q; want EAR99", item.ECCNEAR99)
	}
	if item.Description != "Graded Cards" || item.ObjectID != "item-1" {
		t.Errorf("unexpected customs item: %+v", item)
	}
}

func TestCustomsItemInput_OmitsEmptyEUProductIdentifiers(t *testing.T) {
	data, err := json.Marshal(CustomsItemInput{Description: "Graded Cards"})
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"sku_code", "manufacturer_code", "manufacturer_standard_code", "eu_exempt_category"} {
		if _, exists := fields[key]; exists {
			t.Errorf("empty %s must be omitted", key)
		}
	}
}

func TestCustomsItemInput_EncodesEUProductIdentifiers(t *testing.T) {
	input := CustomsItemInput{
		Description:              "Sneakers",
		SKUCode:                  "HM-123",
		ManufacturerCode:         "DZ5485-612",
		ManufacturerStandardCode: "00012345678905",
		EUExemptCategory:         true,
	}
	data, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"sku_code":                   `"HM-123"`,
		"manufacturer_code":          `"DZ5485-612"`,
		"manufacturer_standard_code": `"00012345678905"`,
		"eu_exempt_category":         `true`,
	}
	for key, value := range want {
		if string(fields[key]) != value {
			t.Errorf("%s = %s; want %s", key, fields[key], value)
		}
	}
}

func TestCustomsItem_DecodesEUProductIdentifiers(t *testing.T) {
	var item CustomsItem
	err := json.Unmarshal([]byte(`{"object_id":"item-1","sku_code":"HM-123","manufacturer_code":"ACME-TS-001","manufacturer_standard_code":"00012345678905","eu_exempt_category":true}`), &item)
	if err != nil {
		t.Fatal(err)
	}
	if item.SKUCode != "HM-123" || item.ManufacturerCode != "ACME-TS-001" || item.ManufacturerStandardCode != "00012345678905" || !item.EUExemptCategory {
		t.Errorf("unexpected customs item: %+v", item)
	}
}

func TestCustomsDeclarationInput_RecipientIsBusiness(t *testing.T) {
	for _, business := range []bool{true, false} {
		data, err := json.Marshal(CustomsDeclarationInput{RecipientIsBusiness: business})
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		value, exists := fields["recipient_is_business"]
		if !business {
			if exists {
				t.Error("false recipient_is_business must be omitted")
			}
			continue
		}
		if string(value) != "true" {
			t.Errorf("recipient_is_business = %s; want true", value)
		}
	}
}
