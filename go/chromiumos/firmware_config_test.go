// Copyright 2026 The ChromiumOS Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package chromiumos

import (
	"testing"

	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
)

func sampleSignedModelConfig() *FirmwareConfigForModel {
	return &FirmwareConfigForModel{
		Model: "aneto",
		FwConfig: &FirmwareConfiguration{
			FwConfig: []*FirmwareDescriptor{
				{
					Readability: []FirmwareDescriptor_ReadabilityType{
						FirmwareDescriptor_RO,
						FirmwareDescriptor_RW,
					},
					Fw: &FirmwareVersionInfo{
						Info: &FirmwareVersionInfo_Shellball{
							Shellball: &FirmwareTargetArchive{
								Archive: &FirmwareTargetArchive_FwArchive{
									FwArchive: &FirmwareArchive{
										Uri:    "gs://bucket/shellball.bin",
										Sha256: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
									},
								},
							},
						},
					},
				},
				{
					Readability: []FirmwareDescriptor_ReadabilityType{
						FirmwareDescriptor_RO,
					},
					Fw: &FirmwareVersionInfo{
						Info: &FirmwareVersionInfo_Fpmcu{
							Fpmcu: &FirmwareTargetArchive{
								Archive: &FirmwareTargetArchive_FwArchive{
									FwArchive: &FirmwareArchive{
										Uri:     "gs://bucket/bloonchipper.bin",
										Sha256:  "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210",
										Variant: "bloonchipper",
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func TestFirmwareConfigShellballAndVariantWireRoundTrip(t *testing.T) {
	want := sampleSignedModelConfig()
	wire, err := proto.Marshal(want)
	if err != nil {
		t.Fatalf("proto.Marshal(%v) failed: %v", want, err)
	}
	got := &FirmwareConfigForModel{}
	if err := proto.Unmarshal(wire, got); err != nil {
		t.Fatalf("proto.Unmarshal(%x) failed: %v", wire, err)
	}
	if !proto.Equal(got, want) {
		t.Errorf("proto.Unmarshal(%x) = %v, want %v", wire, got, want)
	}
}

func TestFirmwareConfigShellballAndVariantTextprotoUnmarshal(t *testing.T) {
	const input = `model: "aneto"
fw_config {
  fw_config {
    readability: RO
    readability: RW
    fw {
      shellball {
        fw_archive {
          uri: "gs://bucket/shellball.bin"
          sha256: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
        }
      }
    }
  }
  fw_config {
    readability: RO
    fw {
      fpmcu {
        fw_archive {
          uri: "gs://bucket/bloonchipper.bin"
          sha256: "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"
          variant: "bloonchipper"
        }
      }
    }
  }
}
`
	want := sampleSignedModelConfig()
	got := &FirmwareConfigForModel{}
	if err := prototext.Unmarshal([]byte(input), got); err != nil {
		t.Fatalf("prototext.Unmarshal(%q) failed: %v", input, err)
	}
	if !proto.Equal(got, want) {
		t.Errorf("prototext.Unmarshal(%q) = %v, want %v", input, got, want)
	}
}
