// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package rust

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	libconfig "github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/parser"
)

func TestGenerateConvert(t *testing.T) {
	for _, test := range []struct {
		name        string
		makeMessage func() (*api.Message, []string)
		want        string
	}{
		{
			name: "simple message with two string fields",
			makeMessage: func() (*api.Message, []string) {
				msg := api.NewTestMessage("SimpleMessage").WithPackage("test.v1").WithFields(
					api.NewTestField("field1").WithType(api.TypezString),
					api.NewTestField("field2").WithType(api.TypezString),
				)
				return msg, nil
			},
			want: `impl gaxi::prost::ToProto<SimpleMessage> for crate::model::SimpleMessage {
    type Output = SimpleMessage;
    fn to_proto(self) -> std::result::Result<SimpleMessage, gaxi::prost::ConvertError> {
        Ok(Self::Output {
            field1: gaxi::prost::ToProto::<std::string::String>::to_proto(self.field1)?,
            field2: gaxi::prost::ToProto::<std::string::String>::to_proto(self.field2)?,
        })
    }
}

impl gaxi::prost::FromProto<crate::model::SimpleMessage> for SimpleMessage {
    fn cnv(self) -> std::result::Result<crate::model::SimpleMessage, gaxi::prost::ConvertError> {
        Ok(
            crate::model::SimpleMessage::new()
                .set_field1(self.field1)
                .set_field2(self.field2)
        )
    }
}`,
		},
		{
			name: "message with two singular string fields and one skipped",
			makeMessage: func() (*api.Message, []string) {
				skippedField := api.NewTestField("field2").WithType(api.TypezString)
				msg := api.NewTestMessage("MessageWithSkippedString").WithPackage("test.v1").WithFields(
					api.NewTestField("field1").WithType(api.TypezString),
					skippedField,
				)
				return msg, []string{skippedField.ID()}
			},
			want: `impl gaxi::prost::ToProto<MessageWithSkippedString> for crate::model::MessageWithSkippedString {
    type Output = MessageWithSkippedString;
    fn to_proto(self) -> std::result::Result<MessageWithSkippedString, gaxi::prost::ConvertError> {
        Ok(Self::Output {
            field1: gaxi::prost::ToProto::<std::string::String>::to_proto(self.field1)?,
            ..Self::Output::default()
        })
    }
}

impl gaxi::prost::FromProto<crate::model::MessageWithSkippedString> for MessageWithSkippedString {
    fn cnv(self) -> std::result::Result<crate::model::MessageWithSkippedString, gaxi::prost::ConvertError> {
        Ok(
            crate::model::MessageWithSkippedString::new()
                .set_field1(self.field1)
        )
    }
}`,
		},
		{
			name: "message with skipped any field",
			makeMessage: func() (*api.Message, []string) {
				anyMsg := api.NewTestMessage("Any").WithID(api.WktAnyID)
				skippedField := api.NewTestField("field2").WithMessageType(anyMsg)
				msg := api.NewTestMessage("MessageWithSkippedAny").WithPackage("test.v1").WithFields(
					api.NewTestField("field1").WithType(api.TypezString),
					skippedField,
				)
				return msg, []string{skippedField.ID()}
			},
			want: `impl gaxi::prost::ToProto<MessageWithSkippedAny> for crate::model::MessageWithSkippedAny {
    type Output = MessageWithSkippedAny;
    fn to_proto(self) -> std::result::Result<MessageWithSkippedAny, gaxi::prost::ConvertError> {
        Ok(Self::Output {
            field1: gaxi::prost::ToProto::<std::string::String>::to_proto(self.field1)?,
            ..Self::Output::default()
        })
    }
}

impl gaxi::prost::FromProto<crate::model::MessageWithSkippedAny> for MessageWithSkippedAny {
    fn cnv(self) -> std::result::Result<crate::model::MessageWithSkippedAny, gaxi::prost::ConvertError> {
        Ok(
            crate::model::MessageWithSkippedAny::new()
                .set_field1(self.field1)
        )
    }
}`,
		},
		{
			name: "message with proto2 optional fields",
			makeMessage: func() (*api.Message, []string) {
				enum := api.NewTestEnum("Label").WithValues(api.NewTestEnumValue("LABEL_OPTIONAL", 1))
				msg := api.NewTestMessage("Proto2Message").WithPackage("test.v1").WithEnums(enum).WithFields(
					api.NewTestField("name").WithType(api.TypezString).WithProto2Optional(),
					api.NewTestField("number").WithType(api.TypezInt32).WithProto2Optional(),
					api.NewTestField("label").WithEnumType(enum).WithProto2Optional(),
					api.NewTestField("enabled").WithType(api.TypezBool).WithProto2Optional(),
					api.NewTestField("required_name").WithType(api.TypezString),
				)
				return msg, nil
			},
			want: `impl gaxi::prost::ToProto<Proto2Message> for crate::model::Proto2Message {
    type Output = Proto2Message;
    fn to_proto(self) -> std::result::Result<Proto2Message, gaxi::prost::ConvertError> {
        Ok(Self::Output {
            name: Some(gaxi::prost::ToProto::<std::string::String>::to_proto(self.name)?).filter(|v| !wkt::internal::is_default(v)),
            number: Some(gaxi::prost::ToProto::<i32>::to_proto(self.number)?).filter(|v| !wkt::internal::is_default(v)),
            label: Some(gaxi::prost::ToProto::<proto2_message::Label>::to_proto(self.label)?).filter(|v| !wkt::internal::is_default(v)),
            enabled: Some(gaxi::prost::ToProto::<bool>::to_proto(self.enabled)?).filter(|v| !wkt::internal::is_default(v)),
            required_name: gaxi::prost::ToProto::<std::string::String>::to_proto(self.required_name)?,
        })
    }
}

impl gaxi::prost::FromProto<crate::model::Proto2Message> for Proto2Message {
    fn cnv(self) -> std::result::Result<crate::model::Proto2Message, gaxi::prost::ConvertError> {
        Ok(
            crate::model::Proto2Message::new()
                .set_name(self.name.unwrap_or_default())
                .set_number(self.number.unwrap_or_default())
                .set_label(self.label.unwrap_or_default())
                .set_enabled(self.enabled.unwrap_or_default())
                .set_required_name(self.required_name)
        )
    }
}`,
		},
		{
			name: "message with optional, repeated, map, and oneof fields",
			makeMessage: func() (*api.Message, []string) {
				childMsg := api.NewTestMessage("Child").WithFields(
					api.NewTestField("value").WithType(api.TypezString),
				)
				mapType := api.NewTestMap("$Map", api.TypezString, api.TypezInt32)
				oneof := api.NewTestOneOf("choice").WithFields(
					api.NewTestField("option_a").WithType(api.TypezString),
				)
				msg := api.NewTestMessage("ComplexMessage").
					WithPackage("test.v1").
					WithMessages(childMsg).
					WithOneOfs(oneof)
				msg.WithFields(
					api.NewTestField("opt_child").WithMessageType(childMsg).WithOptional(),
					api.NewTestField("parent").WithMessageType(msg).WithOptional(),
					api.NewTestField("tags").WithType(api.TypezString).WithRepeated(),
					api.NewTestField("labels").WithMapType(mapType),
				)
				return msg, nil
			},
			want: `impl gaxi::prost::ToProto<ComplexMessage> for crate::model::ComplexMessage {
    type Output = ComplexMessage;
    fn to_proto(self) -> std::result::Result<ComplexMessage, gaxi::prost::ConvertError> {
        Ok(Self::Output {
            opt_child: self.opt_child.map(gaxi::prost::ToProto::<complex_message::Child>::to_proto).transpose()?,
            parent: self.parent.map(|v| gaxi::prost::ToProto::<ComplexMessage>::to_proto(*v).map(std::boxed::Box::new)).transpose()?,
            tags: self.tags
                .into_iter()
                .map(gaxi::prost::ToProto::<std::string::String>::to_proto)
                .collect::<std::result::Result<std::vec::Vec<_>, _>>()?,
            labels: self.labels
                .into_iter()
                .map(|(k, v)| {
                    gaxi::prost::pair_transpose(gaxi::prost::ToProto::<std::string::String>::to_proto(k), gaxi::prost::ToProto::<i32>::to_proto(v))
                }).collect::<std::result::Result<std::collections::HashMap<_, _>, _>>()?,
            choice: self.choice.map(gaxi::prost::ToProto::<complex_message::Choice>::to_proto).transpose()?,
        })
    }
}

impl gaxi::prost::FromProto<crate::model::ComplexMessage> for ComplexMessage {
    fn cnv(self) -> std::result::Result<crate::model::ComplexMessage, gaxi::prost::ConvertError> {
        Ok(
            crate::model::ComplexMessage::new()
                .set_or_clear_opt_child(self.opt_child.map(gaxi::prost::FromProto::<crate::model::complex_message::Child>::cnv).transpose()?)
                .set_or_clear_parent(self.parent.map(|v| gaxi::prost::FromProto::<crate::model::ComplexMessage>::cnv(*v)).transpose()?)
                .set_tags(self.tags.into_iter().map(gaxi::prost::FromProto::<std::string::String>::cnv)
                    .collect::<std::result::Result<std::vec::Vec<_>, _>>()?)
                .set_labels(self.labels.into_iter()
                    .map(|(k, v)| {
                        gaxi::prost::pair_transpose(gaxi::prost::FromProto::<std::string::String>::cnv(k), gaxi::prost::FromProto::<i32>::cnv(v))
                    }).collect::<std::result::Result<std::collections::HashMap<_, _>, _>>()?)
                .set_choice(self.choice.map(gaxi::prost::FromProto::<crate::model::complex_message::Choice>::cnv).transpose()?)
        )
    }
}`,
		},
		{
			name: "message with optional enum and enum-valued map",
			makeMessage: func() (*api.Message, []string) {
				enum := api.NewTestEnum("State").WithValues(api.NewTestEnumValue("STATE_ACTIVE", 1))
				msg := api.NewTestMessage("EnumMessage").WithPackage("test.v1").WithEnums(enum)
				mapType := api.NewTestMapWithFields("$Map",
					api.NewTestField("key").WithType(api.TypezString),
					api.NewTestField("value").WithEnumType(enum),
				)
				msg.WithFields(
					api.NewTestField("opt_state").WithEnumType(enum).WithOptional(),
					api.NewTestField("states").WithMapType(mapType),
				)
				return msg, nil
			},
			want: `impl gaxi::prost::ToProto<EnumMessage> for crate::model::EnumMessage {
    type Output = EnumMessage;
    fn to_proto(self) -> std::result::Result<EnumMessage, gaxi::prost::ConvertError> {
        Ok(Self::Output {
            opt_state: self.opt_state.map(gaxi::prost::ToProto::<enum_message::State>::to_proto).transpose()?,
            states: self.states
                .into_iter()
                .map(|(k, v)| {
                    gaxi::prost::pair_transpose(gaxi::prost::ToProto::<std::string::String>::to_proto(k), gaxi::prost::ToProto::<enum_message::State>::to_proto(v))
                }).collect::<std::result::Result<std::collections::HashMap<_, _>, _>>()?,
        })
    }
}

impl gaxi::prost::FromProto<crate::model::EnumMessage> for EnumMessage {
    fn cnv(self) -> std::result::Result<crate::model::EnumMessage, gaxi::prost::ConvertError> {
        Ok(
            crate::model::EnumMessage::new()
                .set_or_clear_opt_state(self.opt_state.map(crate::model::enum_message::State::from))
                .set_states(self.states.into_iter()
                    .map(|(k, v)| {
                        gaxi::prost::pair_transpose(gaxi::prost::FromProto::<std::string::String>::cnv(k), Ok(crate::model::enum_message::State::from(v)))
                    }).collect::<std::result::Result<std::collections::HashMap<_, _>, _>>()?)
        )
    }
}`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			message, skippedIDs := test.makeMessage()
			outDir := t.TempDir()
			model := api.NewTestAPI([]*api.Message{message}, nil, nil)
			if err := api.CrossReference(model); err != nil {
				t.Fatal(err)
			}
			api.LabelRecursiveFields(model)
			if len(skippedIDs) > 0 {
				if err := api.SkipModelElements(model, api.ModelOverride{SkippedIDs: skippedIDs}); err != nil {
					t.Fatal(err)
				}
			}

			cfg := &parser.ModelConfig{
				SpecificationFormat: libconfig.SpecProtobuf,
				Codec: map[string]string{
					"package:wkt":       "source=google.protobuf,package=google-cloud-wkt",
					"template-override": "templates/convert-prost",
				},
			}
			if err := Generate(t.Context(), model, outDir, cfg); err != nil {
				t.Fatal(err)
			}

			contents, err := os.ReadFile(filepath.Join(outDir, "convert.rs"))
			if err != nil {
				t.Fatal(err)
			}
			got := extractBlock(t, string(contents), "impl gaxi::prost::ToProto<"+message.Name()+">", "\n        )\n    }\n}")
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestGenerateConvertOneOf(t *testing.T) {
	typeSchemaMsg := api.NewTestMessage("TypeSchema")
	inlineSchemaMsg := api.NewTestMessage("InlineSchema").WithFields(
		api.NewTestField("items").WithMessageType(typeSchemaMsg).WithOptional(),
	)
	refSchemaMsg := api.NewTestMessage("ReferenceSchema").WithFields(
		api.NewTestField("tool").WithType(api.TypezString),
	)
	typeSchemaMsg.WithOneOfs(
		api.NewTestOneOf("schema").WithFields(
			api.NewTestField("inline_schema").WithMessageType(inlineSchemaMsg),
			api.NewTestField("reference_schema").WithMessageType(refSchemaMsg),
			api.NewTestField("name").WithType(api.TypezString),
		),
	)

	outDir := t.TempDir()
	model := api.NewTestAPI([]*api.Message{typeSchemaMsg, inlineSchemaMsg, refSchemaMsg}, nil, nil)
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}

	cfg := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecProtobuf,
		Codec: map[string]string{
			"package:wkt":       "source=google.protobuf,package=google-cloud-wkt",
			"template-override": "templates/convert-prost",
		},
	}
	if err := Generate(t.Context(), model, outDir, cfg); err != nil {
		t.Fatal(err)
	}

	contents, err := os.ReadFile(filepath.Join(outDir, "convert.rs"))
	if err != nil {
		t.Fatal(err)
	}
	contentStr := string(contents)

	t.Run("ToProto", func(t *testing.T) {
		want := `impl gaxi::prost::ToProto<type_schema::Schema> for crate::model::type_schema::Schema {
    type Output = type_schema::Schema;
    fn to_proto(self) -> std::result::Result<Self::Output, gaxi::prost::ConvertError> {
        match self {
            Self::InlineSchema(v) => Ok(Self::Output::InlineSchema(std::boxed::Box::new(gaxi::prost::ToProto::<InlineSchema>::to_proto(*v)?))),
            Self::ReferenceSchema(v) => Ok(Self::Output::ReferenceSchema(gaxi::prost::ToProto::<ReferenceSchema>::to_proto(*v)?)),
            Self::Name(v) => Ok(Self::Output::Name(gaxi::prost::ToProto::<std::string::String>::to_proto(v)?)),
        }
    }
}`
		got := extractBlock(t, contentStr, "impl gaxi::prost::ToProto<type_schema::Schema>", "\n        }\n    }\n}")
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("FromProto", func(t *testing.T) {
		want := `impl gaxi::prost::FromProto<crate::model::type_schema::Schema> for type_schema::Schema {
    fn cnv(self) -> std::result::Result<crate::model::type_schema::Schema, gaxi::prost::ConvertError> {
        use crate::model::type_schema::Schema as T;
        match self {
            Self::InlineSchema(v) => Ok(T::InlineSchema(std::boxed::Box::new(gaxi::prost::FromProto::<crate::model::InlineSchema>::cnv(*v)?))),
            Self::ReferenceSchema(v) => Ok(T::ReferenceSchema(std::boxed::Box::new(gaxi::prost::FromProto::<crate::model::ReferenceSchema>::cnv(v)?))),
            Self::Name(v) => Ok(T::Name(gaxi::prost::FromProto::<std::string::String>::cnv(v)?)),
        }
    }
}`
		got := extractBlock(t, contentStr, "impl gaxi::prost::FromProto<crate::model::type_schema::Schema>", "\n        }\n    }\n}")
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})
}

func TestGenerateConvertAcronyms(t *testing.T) {
	dataStoreSpecMsg := api.NewTestMessage("DataStoreSpec").
		WithFields(
			api.NewTestField("data_store").WithType(api.TypezString),
		)

	nestedEnum := api.NewTestEnum("IPMode").
		WithValues(
			api.NewTestEnumValue("IP_MODE_UNSPECIFIED", 0),
			api.NewTestEnumValue("DYNAMIC_IP", 1),
		)

	vertexAISearchMsg := api.NewTestMessage("VertexAISearch").
		WithPackage("test.v1").
		WithFields(
			api.NewTestField("serving_config").WithType(api.TypezString),
		).
		WithMessages(dataStoreSpecMsg).
		WithEnums(nestedEnum)

	ipVersionEnum := api.NewTestEnum("IPVersion").
		WithPackage("test.v1").
		WithValues(
			api.NewTestEnumValue("IP_VERSION_UNSPECIFIED", 0),
			api.NewTestEnumValue("IPV4", 1),
			api.NewTestEnumValue("IPV6", 2),
		)

	retrievalMsg := api.NewTestMessage("Retrieval").
		WithPackage("test.v1").
		WithOneOfs(
			api.NewTestOneOf("source").WithFields(
				api.NewTestField("vertex_ai_search").WithMessageType(vertexAISearchMsg),
				api.NewTestField("disable_attribution").WithType(api.TypezBool),
			),
		)

	extDNSConfigMsg := api.NewTestMessage("DNSConfig").WithPackage("google.type")

	dnsMethod := api.NewTestMethod("GetDNS").WithInput(extDNSConfigMsg).WithOutput(extDNSConfigMsg)
	dnsService := api.NewTestService("DNSService").WithPackage("test.v1").WithMethods(dnsMethod)

	outDir := t.TempDir()
	model := api.NewTestAPI([]*api.Message{vertexAISearchMsg, retrievalMsg}, []*api.Enum{ipVersionEnum}, []*api.Service{dnsService})
	model = api.NewAPIBuilderFrom(model).
		WithExternalMessages(extDNSConfigMsg).
		AddMessage(extDNSConfigMsg).
		BuildWithoutValidations()
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}

	cfg := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecProtobuf,
		Codec: map[string]string{
			"package:wkt":               "source=google.protobuf,package=google-cloud-wkt",
			"package:google-cloud-type": "source=google.type,package=google-cloud-type",
			"template-override":         "templates/convert-prost",
			"prost-path":                "crate::prost",
		},
	}
	if err := Generate(t.Context(), model, outDir, cfg); err != nil {
		t.Fatal(err)
	}

	contents, err := os.ReadFile(filepath.Join(outDir, "convert.rs"))
	if err != nil {
		t.Fatal(err)
	}
	contentStr := string(contents)

	for _, test := range []struct {
		name      string
		start     string
		end       string
		wantBlock string
	}{
		{
			name:  "top-level message with acronym ToProto",
			start: "impl gaxi::prost::ToProto<VertexAiSearch>",
			end:   "\n        })\n    }\n}",
			wantBlock: `impl gaxi::prost::ToProto<VertexAiSearch> for crate::model::VertexAISearch {
    type Output = VertexAiSearch;
    fn to_proto(self) -> std::result::Result<VertexAiSearch, gaxi::prost::ConvertError> {
        Ok(Self::Output {
            serving_config: gaxi::prost::ToProto::<std::string::String>::to_proto(self.serving_config)?,
        })
    }
}`,
		},
		{
			name:  "top-level message with acronym FromProto",
			start: "impl gaxi::prost::FromProto<crate::model::VertexAISearch>",
			end:   "\n        )\n    }\n}",
			wantBlock: `impl gaxi::prost::FromProto<crate::model::VertexAISearch> for VertexAiSearch {
    fn cnv(self) -> std::result::Result<crate::model::VertexAISearch, gaxi::prost::ConvertError> {
        Ok(
            crate::model::VertexAISearch::new()
                .set_serving_config(self.serving_config)
        )
    }
}`,
		},
		{
			name:  "nested message inside message with acronym ToProto",
			start: "impl gaxi::prost::ToProto<vertex_ai_search::DataStoreSpec>",
			end:   "\n        })\n    }\n}",
			wantBlock: `impl gaxi::prost::ToProto<vertex_ai_search::DataStoreSpec> for crate::model::vertex_ai_search::DataStoreSpec {
    type Output = vertex_ai_search::DataStoreSpec;
    fn to_proto(self) -> std::result::Result<vertex_ai_search::DataStoreSpec, gaxi::prost::ConvertError> {
        Ok(Self::Output {
            data_store: gaxi::prost::ToProto::<std::string::String>::to_proto(self.data_store)?,
        })
    }
}`,
		},
		{
			name:  "enum with acronym ToProto",
			start: "impl gaxi::prost::ToProto<IpVersion>",
			end:   "    }\n}",
			wantBlock: `impl gaxi::prost::ToProto<IpVersion> for crate::model::IPVersion {
    type Output = i32;
    fn to_proto(self) -> std::result::Result<Self::Output, gaxi::prost::ConvertError> {
        self.value().ok_or(gaxi::prost::ConvertError::EnumNoIntegerValue("crate::model::IPVersion"))
    }
}`,
		},
		{
			name:  "nested enum with acronym inside message with acronym ToProto",
			start: "impl gaxi::prost::ToProto<vertex_ai_search::IpMode>",
			end:   "    }\n}",
			wantBlock: `impl gaxi::prost::ToProto<vertex_ai_search::IpMode> for crate::model::vertex_ai_search::IPMode {
    type Output = i32;
    fn to_proto(self) -> std::result::Result<Self::Output, gaxi::prost::ConvertError> {
        self.value().ok_or(gaxi::prost::ConvertError::EnumNoIntegerValue("crate::model::vertex_ai_search::IPMode"))
    }
}`,
		},
		{
			name:  "oneof on message with branch referencing message with acronym ToProto",
			start: "impl gaxi::prost::ToProto<retrieval::Source>",
			end:   "\n        }\n    }\n}",
			wantBlock: `impl gaxi::prost::ToProto<retrieval::Source> for crate::model::retrieval::Source {
    type Output = retrieval::Source;
    fn to_proto(self) -> std::result::Result<Self::Output, gaxi::prost::ConvertError> {
        match self {
            Self::VertexAiSearch(v) => Ok(Self::Output::VertexAiSearch(gaxi::prost::ToProto::<VertexAiSearch>::to_proto(*v)?)),
            Self::DisableAttribution(v) => Ok(Self::Output::DisableAttribution(gaxi::prost::ToProto::<bool>::to_proto(v)?)),
        }
    }
}`,
		},
		{
			name:  "external message with acronym ToProto",
			start: "impl gaxi::prost::ToProto<crate::prost::google::r#type::DnsConfig>",
			end:   "\n        })\n    }\n}",
			wantBlock: `impl gaxi::prost::ToProto<crate::prost::google::r#type::DnsConfig> for google_cloud_type::model::DNSConfig {
    type Output = crate::prost::google::r#type::DnsConfig;
    fn to_proto(self) -> std::result::Result<crate::prost::google::r#type::DnsConfig, gaxi::prost::ConvertError> {
        Ok(Self::Output {
        })
    }
}`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := extractBlock(t, contentStr, test.start, test.end)
			if diff := cmp.Diff(test.wantBlock, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestGenerateConvertOneOfWithSkippedProtoConversion(t *testing.T) {
	typeSchemaMsg := api.NewTestMessage("TypeSchema").WithOneOfs(
		api.NewTestOneOf("schema").WithFields(
			api.NewTestField("name").WithType(api.TypezString),
			api.NewTestField("details").WithType(api.TypezString).WithSkipProtoConversion(),
		),
	)

	outDir := t.TempDir()
	model := api.NewTestAPI([]*api.Message{typeSchemaMsg}, nil, nil)
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}

	cfg := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecProtobuf,
		Codec: map[string]string{
			"package:wkt":       "source=google.protobuf,package=google-cloud-wkt",
			"template-override": "templates/convert-prost",
		},
	}
	if err := Generate(t.Context(), model, outDir, cfg); err != nil {
		t.Fatal(err)
	}

	contents, err := os.ReadFile(filepath.Join(outDir, "convert.rs"))
	if err != nil {
		t.Fatal(err)
	}

	wantToProto := `impl gaxi::prost::ToProto<type_schema::Schema> for crate::model::type_schema::Schema {
    type Output = type_schema::Schema;
    fn to_proto(self) -> std::result::Result<Self::Output, gaxi::prost::ConvertError> {
        match self {
            Self::Name(v) => Ok(Self::Output::Name(gaxi::prost::ToProto::<std::string::String>::to_proto(v)?)),
            Self::Details(_) => Ok(Self::Output::Details(std::default::Default::default())),
        }
    }
}`
	gotToProto := extractBlock(t, string(contents), "impl gaxi::prost::ToProto<type_schema::Schema>", "\n        }\n    }\n}")
	if diff := cmp.Diff(wantToProto, gotToProto); diff != "" {
		t.Errorf("mismatch ToProto (-want +got):\n%s", diff)
	}
}

func TestGenerateConvertImports(t *testing.T) {
	msg := api.NewTestMessage("SimpleMessage").WithPackage("google.cloud.speech.v2")
	outDir := t.TempDir()
	model := api.NewTestAPI([]*api.Message{msg}, nil, nil).
		WithPackageName("google.cloud.speech.v2")
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}

	cfg := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecProtobuf,
		Codec: map[string]string{
			"package:wkt":       "source=google.protobuf,package=google-cloud-wkt",
			"template-override": "templates/convert-prost",
			"prost-path":        "super::prost",
		},
	}
	if err := Generate(t.Context(), model, outDir, cfg); err != nil {
		t.Fatal(err)
	}

	contents, err := os.ReadFile(filepath.Join(outDir, "convert.rs"))
	if err != nil {
		t.Fatal(err)
	}
	contentStr := string(contents)

	wantImports := "use super::prost::google::cloud::speech::v2::*;"
	if !strings.Contains(contentStr, wantImports) {
		t.Errorf("convert.rs missing expected imports %q, got:\n%s", wantImports, contentStr)
	}
}

func TestGenerateConvertOneOf_ReservedRawIdentifiers(t *testing.T) {
	primaryDataSource := api.NewTestMessage("PrimaryProductDataSource").WithOneOfs(
		api.NewTestOneOf("default_rule").WithFields(
			api.NewTestField("self").WithType(api.TypezBool),
			api.NewTestField("crate").WithType(api.TypezString),
			api.NewTestField("super").WithType(api.TypezInt32),
		),
	)

	outDir := t.TempDir()
	model := api.NewTestAPI([]*api.Message{primaryDataSource}, nil, nil)
	if err := api.CrossReference(model); err != nil {
		t.Fatal(err)
	}

	cfg := &parser.ModelConfig{
		SpecificationFormat: libconfig.SpecProtobuf,
		Codec: map[string]string{
			"package:wkt":       "source=google.protobuf,package=google-cloud-wkt",
			"template-override": "templates/convert-prost",
		},
	}
	if err := Generate(t.Context(), model, outDir, cfg); err != nil {
		t.Fatal(err)
	}

	contents, err := os.ReadFile(filepath.Join(outDir, "convert.rs"))
	if err != nil {
		t.Fatal(err)
	}
	contentStr := string(contents)

	wantToProto := `impl gaxi::prost::ToProto<primary_product_data_source::DefaultRule> for crate::model::primary_product_data_source::DefaultRule {
    type Output = primary_product_data_source::DefaultRule;
    fn to_proto(self) -> std::result::Result<Self::Output, gaxi::prost::ConvertError> {
        match self {
            Self::Self_(v) => Ok(Self::Output::Self_(gaxi::prost::ToProto::<bool>::to_proto(v)?)),
            Self::Crate(v) => Ok(Self::Output::Crate(gaxi::prost::ToProto::<std::string::String>::to_proto(v)?)),
            Self::Super(v) => Ok(Self::Output::Super(gaxi::prost::ToProto::<i32>::to_proto(v)?)),
        }
    }
}`
	t.Run("ToProto", func(t *testing.T) {
		gotToProto := extractBlock(t, contentStr, "impl gaxi::prost::ToProto<primary_product_data_source::DefaultRule>", "\n        }\n    }\n}")
		if diff := cmp.Diff(wantToProto, gotToProto); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})

	wantFromProto := `impl gaxi::prost::FromProto<crate::model::primary_product_data_source::DefaultRule> for primary_product_data_source::DefaultRule {
    fn cnv(self) -> std::result::Result<crate::model::primary_product_data_source::DefaultRule, gaxi::prost::ConvertError> {
        use crate::model::primary_product_data_source::DefaultRule as T;
        match self {
            Self::Self_(v) => Ok(T::Self_(gaxi::prost::FromProto::<bool>::cnv(v)?)),
            Self::Crate(v) => Ok(T::Crate(gaxi::prost::FromProto::<std::string::String>::cnv(v)?)),
            Self::Super(v) => Ok(T::Super(gaxi::prost::FromProto::<i32>::cnv(v)?)),
        }
    }
}`
	t.Run("FromProto", func(t *testing.T) {
		gotFromProto := extractBlock(t, contentStr, "impl gaxi::prost::FromProto<crate::model::primary_product_data_source::DefaultRule>", "\n        }\n    }\n}")
		if diff := cmp.Diff(wantFromProto, gotFromProto); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})
}
