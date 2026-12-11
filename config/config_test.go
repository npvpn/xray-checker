package config

import (
	"reflect"
	"testing"

	"github.com/alecthomas/kong"
)

// Разбор как в Parse, но без os.Args и выхода из программы.
func parseEnv(t *testing.T, env map[string]string) CLI {
	t.Helper()
	for k, v := range env {
		t.Setenv(k, v)
	}
	var cli CLI
	parser, err := kong.New(&cli, kong.Vars{"version": "test"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.Parse(nil); err != nil {
		t.Fatal(err)
	}
	return cli
}

// Ловит: список адресов из env читается одной строкой "a,b" — тогда скачивание идёт
// по несуществующему адресу и каждый хост «недоступен»; и смену адреса прямой проверки по умолчанию.
func TestDownloadURLsFromEnv(t *testing.T) {
	cli := parseEnv(t, map[string]string{
		"SUBSCRIPTION_URL":   "https://example.invalid/sub",
		"PROXY_DOWNLOAD_URL": "https://a.example/,https://b.example/",
	})
	if want := []string{"https://a.example/", "https://b.example/"}; !reflect.DeepEqual(cli.Proxy.DownloadUrlTarget, want) {
		t.Errorf("PROXY_DOWNLOAD_URL → %q, ждали %q", cli.Proxy.DownloadUrlTarget, want)
	}
	if want := []string{"https://max.ru/"}; !reflect.DeepEqual(cli.Proxy.DownloadUrlCensor, want) {
		t.Errorf("прямая проверка по умолчанию %q, ждали %q", cli.Proxy.DownloadUrlCensor, want)
	}
	if cli.Proxy.DownloadCensorMinSize != 18000 || cli.Proxy.DownloadMinSize != 51200 {
		t.Errorf("пороги по умолчанию: direct %d (ждали 18000), xray %d (ждали 51200)",
			cli.Proxy.DownloadCensorMinSize, cli.Proxy.DownloadMinSize)
	}

	cli = parseEnv(t, map[string]string{
		"SUBSCRIPTION_URL":          "https://example.invalid/sub",
		"PROXY_DOWNLOAD_URL_CENSOR": "https://max.ru/,https://ya.ru/",
	})
	if len(cli.Proxy.DownloadUrlCensor) != 2 {
		t.Errorf("PROXY_DOWNLOAD_URL_CENSOR → %q, ждали 2 адреса", cli.Proxy.DownloadUrlCensor)
	}
}
