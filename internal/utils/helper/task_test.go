package helper

import (
	"reflect"
	"testing"
)

func TestGenerateIPRangeIsInclusive(t *testing.T) {
	got, err := GenerateIPRange("192.168.1.1", "192.168.1.3")
	if err != nil {
		t.Fatalf("GenerateIPRange returned an error: %v", err)
	}

	want := []string{"192.168.1.1", "192.168.1.2", "192.168.1.3"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GenerateIPRange() = %v, want %v", got, want)
	}
}

func TestGenerateIPRangeSingleAddress(t *testing.T) {
	got, err := GenerateIPRange("10.0.0.1", "10.0.0.1")
	if err != nil {
		t.Fatalf("GenerateIPRange returned an error: %v", err)
	}

	want := []string{"10.0.0.1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GenerateIPRange() = %v, want %v", got, want)
	}
}

func TestGenerateIPRangeRejectsReversedRange(t *testing.T) {
	if _, err := GenerateIPRange("192.168.1.10", "192.168.1.1"); err == nil {
		t.Fatal("expected a reversed range to return an error")
	}
}

func TestGenerateIPRangeRejectsIPv6(t *testing.T) {
	if _, err := GenerateIPRange("2001:db8::1", "2001:db8::3"); err == nil {
		t.Fatal("expected an IPv6 range to return an error")
	}
}

func TestGenerateTargetKeepsReversedRangeLiteral(t *testing.T) {
	got := GenerateTarget("10.0.0.10-10.0.0.1")
	want := []string{"10.0.0.10-10.0.0.1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GenerateTarget() = %v, want %v", got, want)
	}
}

func TestGenerateTargetKeepsHostnameWithHyphen(t *testing.T) {
	got := GenerateTarget("my-site.example.com")
	want := []string{"my-site.example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GenerateTarget() = %v, want %v", got, want)
	}
}

func TestGenerateTargetExpandsCIDRWithoutNetworkAndBroadcast(t *testing.T) {
	got := GenerateTarget("192.168.1.0/30")
	want := []string{"192.168.1.1", "192.168.1.2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GenerateTarget() = %v, want %v", got, want)
	}
}
