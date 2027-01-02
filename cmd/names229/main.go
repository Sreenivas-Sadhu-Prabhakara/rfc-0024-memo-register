package main
import ("fmt"; "strings")
type Host struct { Site int; Name string; Aliases []string }
// Audit uses a case-insensitive teaching namespace, not DNS rules.
func Audit(hosts []Host) []string {
 var issues []string
 sites:=map[int]bool{}; names:=map[string]int{}
 for _,h:=range hosts {
  if h.Site<0 || sites[h.Site] { issues=append(issues,fmt.Sprintf("invalid or duplicate site %d",h.Site)) }; sites[h.Site]=true
  for _,n:=range append([]string{h.Name},h.Aliases...) {
   key:=strings.ToUpper(n)
   if len(n)==0 || len(n)>8 { issues=append(issues,"invalid name length: "+n) }
   if owner,ok:=names[key];ok { issues=append(issues,fmt.Sprintf("duplicate name %s: sites %d and %d",n,owner,h.Site)) } else { names[key]=h.Site }
  }
 }
 return issues
}
func main(){ for _,issue:=range Audit([]Host{{1,"UCLA-NMC",nil},{65,"UCLA-CCN",[]string{"CCN"}},{2,"SRI-ARC",[]string{"NIC"}},{3,"CCN",nil}}) { fmt.Println(issue) } }
