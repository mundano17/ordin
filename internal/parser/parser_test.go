package parser

import (
	"os"
	"testing"
)

func TestRule_validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(r *Rule)
		wantErr bool
	}{
		{
			name:    "valid testcase",
			modify:  func(r *Rule) {},
			wantErr: false,
		},
		{
			name: "invalid name",
			modify: func(r *Rule) {
				r.Options.Name = "["
			},
			wantErr: true,
		},
		{
			name: "invalid extension",
			modify: func(r *Rule) {
				r.Options.Extension = "["
			},
			wantErr: true,
		},
		{
			name: "invalid action",
			modify: func(r *Rule) {
				r.Options.Action = Action{}
			},
			wantErr: true,
		},
		{
			name: "invalid datasize",
			modify: func(r *Rule) {
				r.Options.DataSize = DataSize{
					Enable: true,
					Max:    -1,
					Min:    100,
					Unit:   "MB",
					Equal:  99,
				}
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Rule{
				Name: "testcase",
				Options: RuleOptions{
					Name:      "(?i)module.{0,2}6",
					Extension: ".",
					DataSize: DataSize{
						Max:    10,
						Min:    0,
						Equal:  0,
						Enable: true,
						Unit:   "MB"},
					Action: Action{
						Move:   "/Users/purushotham/Downloads",
						Delete: false},
					Enable:   true,
					Priority: 1,
				}}

			tt.modify(&r)
			gotErr := r.validate()

			if (gotErr != nil) != tt.wantErr {
				t.Errorf("validate() failed: %v", gotErr)
			}
		})
	}
}

func TestDataSize_validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(d *DataSize)
		wantErr bool
	}{
		{
			name:    "valid testcase",
			modify:  func(d *DataSize) {},
			wantErr: false,
		},
		{
			name:    "invalid unit",
			modify:  func(d *DataSize) { d.Unit = "TB" },
			wantErr: true,
		}, {
			name:    "max is negative",
			modify:  func(d *DataSize) { d.Max = -1 },
			wantErr: true,
		},
		{
			name:    "min is negative",
			modify:  func(d *DataSize) { d.Min = -1 },
			wantErr: true,
		},
		{
			name:    "min greater than max",
			modify:  func(d *DataSize) { d.Max = 15000; d.Min = 15001 },
			wantErr: true,
		},
		{
			name: "equal is negative",
			modify: func(d *DataSize) {
				d.Equal = -1
			},
			wantErr: true,
		},
		{
			name: "min and max are 0",
			modify: func(d *DataSize) {
				d.Min = 0
				d.Max = 0
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := DataSize{
				Max:    10,
				Min:    0,
				Equal:  0,
				Enable: true,
				Unit:   "MB"}
			tt.modify(&data)

			gotErr := data.validate()
			if (gotErr != nil) != tt.wantErr {
				t.Errorf("datasize validate() failed: %v", gotErr)
			}

		})
	}
}

func TestAction_validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(a *Action)
		wantErr bool
	}{
		{
			name:    "valid action",
			modify:  func(a *Action) {},
			wantErr: false,
		},
		{
			name: "redundant action field",
			modify: func(a *Action) {
				a.Copy = ""
				a.Move = ""
				a.Delete = false
			},
			wantErr: true,
		},
		{
			name: "invalid move path",
			modify: func(a *Action) {
				a.Move = "./temmp/tmep"
			},
			wantErr: true,
		},
		{
			name: "invalid copy path",
			modify: func(a *Action) {
				a.Copy = "./temmp/tmep"
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmp, err := os.MkdirTemp("./", "")
			if err != nil {
				t.Errorf("action validate() failed: %v", err)
				return
			}
			act := Action{
				Move:   tmp,
				Delete: false}
			tt.modify(&act)

			gotErr := act.validate()
			if (gotErr != nil) != tt.wantErr {
				t.Errorf("action validate() failed: %v", gotErr)
			}

			t.Cleanup(func() {
				os.Remove(tmp)
			})
		})
	}
}

func TestRuleOptions_normalize(t *testing.T) {
	tests := []struct {
		name  string
		r     RuleOptions
		check func(r RuleOptions) bool
	}{
		{
			name: "check everything",
			r: RuleOptions{
				Name:      "",
				Extension: "",
				Action: Action{
					Copy: " /tmp/a",
					Move: "/tmp/b ",
				},
				DataSize: DataSize{
					Enable: true,
					Max:    100000,
					Min:    0,
					Unit:   "kB",
				},
			},
			check: func(r RuleOptions) bool {
				return (r.Name == "." && r.Extension == "." && r.Action.Copy == "/tmp/a" && r.Action.Move == "/tmp/b" && r.DataSize.Unit == "KB")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.r.normalize()
			if tt.check(tt.r) == false {
				t.Error(tt.r)
			}
		})
	}
}
