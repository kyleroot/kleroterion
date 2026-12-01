package kleroterion

import (
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
)

// Real selections: IETF Nominations Committee draws, as their chairs
// announced them. Each gives the random sources, the size of the published
// pool, the key, and the table the chair's program printed. The volunteers'
// names are not needed, and are not reproduced: a selection is a position in
// the published list.
var nomcomSelections = []struct {
	year    string
	url     string
	sources []string
	pool    int
	key     string
	rows    []struct {
		hash     string
		div, pos int
	}
}{
	{
		year: "2004-05",
		url:  "https://datatracker.ietf.org/public/show_nomcom_message.cgi?id=159",
		sources: []string{"36375400", "5489000", "635800", "2286200", "9071100", "55921400",
			"604100", "10167700", "12353900", "4277900", "3887000", "27142600"},
		pool: 123,
		key: "36375400./5489000./635800./2286200./9071100./55921400./604100./" +
			"10167700./12353900./4277900./3887000./27142600./",
		rows: []struct {
			hash     string
			div, pos int
		}{
			{"EDDD46963ADD53CE0FF20E53135D2EF9", 123, 67},
			{"3D5375A4CB1ED87B813D60D8FB0A21B0", 122, 102},
			{"E3C93E854D312C7E21657BFEDE4AC07A", 121, 6},
			{"7FDECF9FE7332032A1ECD02609D31256", 120, 8},
			{"6F35093511BF3FE707377970FBF6266A", 119, 18},
			{"DE1D1FE62F2081C8ACAE2400C02DC6EE", 118, 77},
			{"6D55376D9199CFDE330FACFEF16D106E", 117, 59},
			{"A3368CC379CB590595A4A1AE27A75A12", 116, 110},
			{"F555F025AE82E1DB547BC798A6E7F8D7", 115, 74},
			{"F75B234338477219ADCB5E6991520FC2", 114, 78},
		},
	},
	{
		year: "2012-13",
		url:  "https://datatracker.ietf.org/nomcom/ann/50952/",
		// A lottery's numbers as drawn, out of order, and two national
		// debt figures.
		sources: []string{"17 20 22 35 38 48 36", "90193202", "55598744", "11 17 21 48 50 9 10"},
		pool:    134,
		key:     "17.20.22.35.36.38.48./90193202./55598744./9.10.11.17.21.48.50./",
		rows: []struct {
			hash     string
			div, pos int
		}{
			{"CA30D5996DE35BA57B393541328C4159", 134, 90},
			{"B3EDA7607645301CCCA475B92DA143D3", 133, 25},
			{"EB9B33AB80EB4B74ED8C296181CA26CD", 132, 92},
			{"7F8814853EC0970CA2CBC7F52B255807", 131, 126},
			{"217C398A17E1F964E71D474C1CD42E29", 130, 24},
			{"A208DB692053903684516875B6931CEF", 129, 31},
			{"D63518EF791A77442A223253298A9974", 128, 122},
			{"AE454018265DF1B297350902E4362582", 127, 96},
			{"6B0218D4AD58756E242BDE2FF1509633", 126, 81},
			{"10A682CB3BF7C10E3B96487B5DAFE4A9", 125, 132},
			{"BB88A0DA78260E1B09825F15628A7965", 124, 2},
			{"6168D40CF2EB896E0E13AF709E8998B2", 123, 41},
		},
	},
	{
		year: "2013-14",
		url:  "https://mailarchive.ietf.org/arch/msg/ietf-announce/cajrpb0nRHR9FDLJF2st34GewyY/",
		// Written with leading zeros, which the key drops.
		sources: []string{"07 08 11 17 19 25 46", "08285182", "60115701", "18 26 32 33 42 02 03"},
		pool:    154,
		key:     "7.8.11.17.19.25.46./8285182./60115701./2.3.18.26.32.33.42./",
		rows: []struct {
			hash     string
			div, pos int
		}{
			{"D31D1C4AC453CA37989E9920B4E9BC03", 154, 138},
			{"7D4981E47C3C36BC96014648D7B5BA81", 153, 151},
			{"15487BEAE370809B0FBA261900BCA388", 152, 89},
			{"CA3AA0213C2806E5862C840B95BC3241", 151, 112},
			{"2F535522AA633A910133065D2CF8D5DE", 150, 117},
			{"21BF818EEE3464A1FC754EBF0C10A07E", 149, 145},
			{"4BBBB6890F39575B1301647FE330AEEA", 148, 118},
			{"E127386593045A7ED46091427E85F242", 147, 143},
			{"2606896E805BF31DC4135043A3C9BFAB", 146, 144},
			{"8D1BD67E08298BB0A91BCE81AA683D68", 145, 122},
			{"618467D70D20C18B509E402DCA2E679D", 144, 95},
		},
	},
}

// The package reproduces each announced selection: the same key, and for
// every row the same hash, divisor and position in the published list.
func TestPublishedNomComSelections(t *testing.T) {
	for _, nomcom := range nomcomSelections {
		t.Run(nomcom.year, func(t *testing.T) {
			names := make([]string, nomcom.pool)
			for i := range names {
				names[i] = fmt.Sprintf("volunteer %d", i+1)
			}
			lottery, err := NewLottery(nomcom.sources, names)
			if err != nil {
				t.Fatal(err)
			}
			if lottery.Key() != nomcom.key {
				t.Errorf("key = %q, announced as %q", lottery.Key(), nomcom.key)
			}
			steps, err := lottery.Steps(len(nomcom.rows))
			if err != nil {
				t.Fatal(err)
			}
			for i, want := range nomcom.rows {
				got := steps[i]
				gotHash := strings.ToUpper(hex.EncodeToString(got.Hash[:]))
				if gotHash != want.hash || got.Remaining != want.div || got.Position != want.pos {
					t.Errorf("selection %d = hash %s, div %d, position %d; announced as hash %s, div %d, position %d (%s)",
						i+1, gotHash, got.Remaining, got.Position, want.hash, want.div, want.pos, nomcom.url)
				}
			}
		})
	}
}
