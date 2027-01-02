package main
import ("reflect"; "testing")
func TestRegistry(t *testing.T){
 cases:=[]struct{name string; hosts []Host; want []string}{
 {"valid",[]Host{{1,"UCLA-NMC",nil},{65,"UCLA-CCN",[]string{"CCN"}}},nil},
 {"alias collision",[]Host{{1,"ONE",[]string{"Alias"}},{2,"alias",nil}},[]string{"duplicate name alias: sites 1 and 2"}},
 {"duplicate site",[]Host{{1,"ONE",nil},{1,"TWO",nil}},[]string{"invalid or duplicate site 1"}},
 {"length",[]Host{{1,"123456789",[]string{""}}},[]string{"invalid name length: 123456789","invalid name length: "}},
 {"eight bytes",[]Host{{0,"12345678",nil}},nil},
 }
 for _,c:=range cases {t.Run(c.name,func(t *testing.T){if got:=Audit(c.hosts);!reflect.DeepEqual(got,c.want){t.Fatalf("got %v want %v",got,c.want)}})}
}
