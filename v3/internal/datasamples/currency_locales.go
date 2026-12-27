package datasamples

var

// currencyLocales are each currency's usual locale, offered first on the
// Project page; config.locale stays unset until someone chooses one.
currencyLocales = map[string]string{
	"USD": "en-US", "GBP": "en-GB", "JPY": "ja-JP", "CAD": "en-CA", "AUD": "en-AU", "NZD": "en-NZ",
	"CHF": "de-CH", "INR": "en-IN", "SEK": "sv-SE", "NOK": "nb-NO", "DKK": "da-DK", "PLN": "pl-PL",
	"BRL": "pt-BR", "MXN": "es-MX", "EUR": "de-DE",
}
