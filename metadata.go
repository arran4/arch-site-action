package main
import ("bufio";"fmt";"os";"path/filepath";"strings")
const kind="Arch"
type values map[string][]string
func first(v values,k string)string { if len(v[k])>0{return v[k][0]};return "" }
func parseSRCINFO(text string)([]values,error){
 base:=values{};var list []values;cur:=base
 sc:=bufio.NewScanner(strings.NewReader(text));sc.Buffer(make([]byte,4096),1024*1024)
 for sc.Scan(){l:=strings.TrimSpace(sc.Text());if l==""||strings.HasPrefix(l,"#"){continue};k,v,ok:=strings.Cut(l," = ");if !ok{return nil,fmt.Errorf("invalid SRCINFO line %q",l)};if k=="pkgname"{cur=values{};list=append(list,cur)};cur[k]=append(cur[k],v)}
 if e:=sc.Err();e!=nil{return nil,e};if len(list)==0{return nil,fmt.Errorf("missing pkgname")}
 for _,p:=range list{for k,v:=range base{if _,ok:=p[k];!ok{p[k]=v}}};return list,nil
}
func load(root,meta string,s Site)([]Package,error){
 var out []Package
 err:=walk(root,"PKGBUILD",func(recipe string)error{
  d:=rel(root,filepath.Dir(recipe));b,e:=os.ReadFile(filepath.Join(meta,filepath.FromSlash(d),".SRCINFO"));if e!=nil{return fmt.Errorf("%s: %w",recipe,e)}
  list,e:=parseSRCINFO(string(b));if e!=nil{return fmt.Errorf("%s: %w",recipe,e)}
  for _,v:=range list{
   ver:=first(v,"pkgver");if ver==""{return fmt.Errorf("%s: missing pkgver",recipe)};if r:=first(v,"pkgrel");r!=""{ver+="-"+r};if epoch:=first(v,"epoch");epoch!=""&&epoch!="0"{ver=epoch+":"+ver}
   p:=Package{Name:first(v,"pkgname"),Version:ver,Description:first(v,"pkgdesc"),Homepage:first(v,"url"),Recipe:rel(root,recipe),Directory:d}
   p.Install="git clone "+s.Clone+"\ncd "+filepath.Base(s.Repository)+"/"+d+"\nless PKGBUILD\nmakepkg -si"
   p.Update="git pull --ff-only\nmakepkg -si";p.Remove="sudo pacman -R "+p.Name
   for _,k:=range []string{"pkgbase","arch","license","depends","makedepends","checkdepends","optdepends","provides","conflicts","replaces"}{for _,x:=range v[k]{add(&p,k,x)}}
   for _,suffix:=range append([]string{""},v["arch"]...){if suffix!=""{suffix="_"+suffix};for _,k:=range []string{"source","md5sums","sha1sums","sha224sums","sha256sums","sha384sums","sha512sums","b2sums","validpgpkeys","depends","makedepends","checkdepends","optdepends"}{if suffix==""&&strings.HasSuffix(k,"depends"){continue};for _,x:=range v[k+suffix]{add(&p,k+suffix,x);if k=="source"&&p.Source==""{_,u,ok:=strings.Cut(x,"::");if !ok{u=x};p.Source=upstream(u)}}}}
   out=append(out,p)
  };return nil
 });return out,err
}
