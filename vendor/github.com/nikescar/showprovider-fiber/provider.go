package showprovider

import (
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ProviderInfo holds the detected hosting provider for this server's external IP.
type ProviderInfo struct {
	ProviderSlug string
	CompanyName  string
	Group        string
	ExternalIP   string
}

// ipResolver abstracts external-IP fetching for testability.
type ipResolver interface {
	ExternalIP() (string, error)
}

var externalIPEndpoints = []string{
	"https://icanhazip.com",
	"https://api.ipify.org",
	"https://checkip.amazonaws.com/",
	"https://ipinfo.io/ip",
	"https://ipecho.net/plain",
}

type defaultResolver struct{}

func (defaultResolver) ExternalIP() (string, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	endpoints := make([]string, len(externalIPEndpoints))
	copy(endpoints, externalIPEndpoints)
	rand.Shuffle(len(endpoints), func(i, j int) { endpoints[i], endpoints[j] = endpoints[j], endpoints[i] })
	var lastErr error
	for _, url := range endpoints {
		resp, err := client.Get(url)
		if err != nil {
			lastErr = err
			continue
		}
		b, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		ip := strings.TrimSpace(string(b))
		if net.ParseIP(ip) != nil {
			return ip, nil
		}
		lastErr = fmt.Errorf("endpoint %s returned non-IP: %q", url, ip)
	}
	return "", fmt.Errorf("all external-ip endpoints failed: %w", lastErr)
}

var (
	onceDetect  sync.Once
	cachedInfo  ProviderInfo
	cachedErr   error
)

func detectProvider(r ipResolver) (ProviderInfo, error) {
	ip, err := r.ExternalIP()
	if err != nil {
		return ProviderInfo{}, err
	}
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return ProviderInfo{}, fmt.Errorf("invalid ip: %s", ip)
	}
	for _, entry := range cidrTable {
		_, network, err := net.ParseCIDR(entry.CIDR)
		if err != nil {
			continue
		}
		if network.Contains(parsed) {
			info := providerMap[entry.Slug]
			info.ProviderSlug = entry.Slug
			info.ExternalIP = ip
			return info, nil
		}
	}
	return ProviderInfo{ExternalIP: ip, CompanyName: "Unknown", ProviderSlug: "unknown"}, nil
}

// DetectProvider returns the hosting provider of this server's external IP.
// Result is cached after the first successful call.
func DetectProvider() (ProviderInfo, error) {
	onceDetect.Do(func() {
		cachedInfo, cachedErr = detectProvider(defaultResolver{})
	})
	return cachedInfo, cachedErr
}

// providerMap maps provider slug to display info.
var providerMap = map[string]ProviderInfo{
	// --- Telecom ---
	"boranet":        {CompanyName: "LG Uplus (주)엘지유플러스", Group: "Telecom"},
	"kidc":           {CompanyName: "LG Uplus (주)엘지유플러스", Group: "Telecom"},
	"lgtelecom":      {CompanyName: "LG Uplus (주)엘지유플러스", Group: "Telecom"},
	"pubnetplus":     {CompanyName: "LG Uplus (주)엘지유플러스", Group: "Telecom"},
	"xpeed":          {CompanyName: "LG Uplus (주)엘지유플러스", Group: "Telecom"},
	"lg-net":         {CompanyName: "LG Uplus (주)엘지유플러스", Group: "Telecom"},
	"kornet":         {CompanyName: "KT (주식회사 케이티)", Group: "Telecom"},
	"ktcloud-net":    {CompanyName: "KT Cloud (주)케이티클라우드", Group: "Telecom"},
	"hcn":            {CompanyName: "KT HCN (주식회사 케이티에이치씨엔)", Group: "Telecom"},
	"sk-telecom-net": {CompanyName: "SK Telecom (에스케이텔레콤(주))", Group: "Telecom"},
	"broadnnet":      {CompanyName: "SK Broadband (에스케이브로드밴드주식회사)", Group: "Telecom"},
	"sktelink":       {CompanyName: "SK Telink (에스케이텔링크주식회사)", Group: "Telecom"},
	"sk-net":         {CompanyName: "SK Networks (SK(주))", Group: "Telecom"},
	"broadbandidc":   {CompanyName: "SK Broadband IDC (에스케이브로드밴드주식회사)", Group: "Telecom"},
	// --- Cloud/IDC ---
	"cafe24":              {CompanyName: "Cafe24 (카페24 주식회사)", Group: "Cloud/IDC"},
	"gabia-ip":            {CompanyName: "Gabia ((주)가비아)", Group: "Cloud/IDC"},
	"kinxinc":             {CompanyName: "KINX (주식회사 케이아이엔엑스)", Group: "Cloud/IDC"},
	"nbp-net":             {CompanyName: "Naver Cloud", Group: "Cloud/IDC"},
	"nhncloud-net":        {CompanyName: "NHN Cloud", Group: "Cloud/IDC"},
	"samsungsds":          {CompanyName: "Samsung SDS (삼성에스디에스(주))", Group: "Cloud/IDC"},
	"daou":                {CompanyName: "Daou Tech (다우기술(주))", Group: "Cloud/IDC"},
	"douzone":             {CompanyName: "Douzone Bizon (더존비즈온(주))", Group: "Cloud/IDC"},
	"hostway":             {CompanyName: "Hostway Korea", Group: "Cloud/IDC"},
	"cdnetworks":          {CompanyName: "CDNetworks", Group: "Cloud/IDC"},
	"dek-net":             {CompanyName: "Digital Edge Korea", Group: "Cloud/IDC"},
	"dreamx":              {CompanyName: "Dreamline (드림라인(주))", Group: "Cloud/IDC"},
	"google-cloud-korea":  {CompanyName: "Google Cloud Korea (구글클라우드코리아(유))", Group: "Cloud/IDC"},
	"abcle":               {CompanyName: "Abcle", Group: "Cloud/IDC"},
	"direct-hosting":      {CompanyName: "Direct Hosting", Group: "Cloud/IDC"},
	"dotname":             {CompanyName: "Dotname Korea", Group: "Cloud/IDC"},
	"dreammark1":          {CompanyName: "Dreammark1", Group: "Cloud/IDC"},
	"egiosnet":            {CompanyName: "Egios Net", Group: "Cloud/IDC"},
	"elimnet":             {CompanyName: "Elim Net", Group: "Cloud/IDC"},
	"exanet":              {CompanyName: "Exanet", Group: "Cloud/IDC"},
	"flexnet":             {CompanyName: "Flexnet", Group: "Cloud/IDC"},
	"fw-idc":              {CompanyName: "FW IDC", Group: "Cloud/IDC"},
	"gdsys":               {CompanyName: "GD Systems", Group: "Cloud/IDC"},
	"gin":                 {CompanyName: "GIN (Global Internet Network)", Group: "Cloud/IDC"},
	"haionnet":            {CompanyName: "Haion Net", Group: "Cloud/IDC"},
	"hinetworks":          {CompanyName: "Hi-Networks", Group: "Cloud/IDC"},
	"hostcenter":          {CompanyName: "Host Center", Group: "Cloud/IDC"},
	"imobiinc":            {CompanyName: "iMobi", Group: "Cloud/IDC"},
	"indiclub":            {CompanyName: "Indiclub", Group: "Cloud/IDC"},
	"inet":                {CompanyName: "INET", Group: "Cloud/IDC"},
	"intcompany":          {CompanyName: "Int Company", Group: "Cloud/IDC"},
	"kdata":               {CompanyName: "K-Data", Group: "Cloud/IDC"},
	"kdtidc":              {CompanyName: "KDT IDC", Group: "Cloud/IDC"},
	"kpin":                {CompanyName: "KPIN", Group: "Cloud/IDC"},
	"lxn":                 {CompanyName: "LXN", Group: "Cloud/IDC"},
	"netip":               {CompanyName: "NetIP", Group: "Cloud/IDC"},
	"nexinno":             {CompanyName: "Nexinno", Group: "Cloud/IDC"},
	"pas":                 {CompanyName: "PAS", Group: "Cloud/IDC"},
	"piranha":             {CompanyName: "Piranha", Group: "Cloud/IDC"},
	"raynet":              {CompanyName: "Raynet", Group: "Cloud/IDC"},
	"rxn":                 {CompanyName: "RXN", Group: "Cloud/IDC"},
	"sbkoreacorp":         {CompanyName: "SB Korea Corp", Group: "Cloud/IDC"},
	"share-dev":           {CompanyName: "Share Dev", Group: "Cloud/IDC"},
	"smileserv":           {CompanyName: "SmileServ", Group: "Cloud/IDC"},
	"triznnetworks":       {CompanyName: "Trizn Networks", Group: "Cloud/IDC"},
	"ulnetworks":          {CompanyName: "UL Networks", Group: "Cloud/IDC"},
	"viaweb":              {CompanyName: "Viaweb", Group: "Cloud/IDC"},
	"withsystems":         {CompanyName: "With Systems", Group: "Cloud/IDC"},
	// --- Cable ---
	"cmbdongbu":    {CompanyName: "CMB 동부", Group: "Cable"},
	"cmbi-netdj":   {CompanyName: "CMB 대전", Group: "Cable"},
	"cmbi-nethk":   {CompanyName: "CMB 홍천", Group: "Cable"},
	"cmbkwangjunet":{CompanyName: "CMB 광주", Group: "Cable"},
	"cmbmutinet":   {CompanyName: "CMB 무진", Group: "Cable"},
	"cmbplusone":   {CompanyName: "CMB+1", Group: "Cable"},
	"cmbsusung":    {CompanyName: "CMB 수성", Group: "Cable"},
	"lg-hellovision":{CompanyName: "LG HelloVision (주식회사 엘지헬로비전)", Group: "Cable"},
	"dlive":        {CompanyName: "D'Live (주식회사 딜라이브)", Group: "Cable"},
	"cablenet":     {CompanyName: "KCTV 제주 ((주)KCTV제주방송)", Group: "Cable"},
	"kctvnet":      {CompanyName: "KCTV 광주", Group: "Cable"},
	"ditizone":     {CompanyName: "DitiZone 성남/분당", Group: "Cable"},
	"jcn":          {CompanyName: "JCN 울산", Group: "Cable"},
	"kcnnet":       {CompanyName: "KCN 군산/익산", Group: "Cable"},
	"nibdigital":   {CompanyName: "NIB Digital 인천", Group: "Cable"},
	"scsnet":       {CompanyName: "SCS 진주/서부경남", Group: "Cable"},
	"gcs":          {CompanyName: "GCS 대구", Group: "Cable"},
	// --- Enterprise ---
	"sinc":          {CompanyName: "Shinsegae I&C (주)신세계아이앤씨", Group: "Enterprise"},
	"ssen":          {CompanyName: "Shinsegae I&C (주)신세계아이앤씨", Group: "Enterprise"},
	"ldcc-safeguard":{CompanyName: "Lotte Innovate (롯데이노베이트 주식회사)", Group: "Enterprise"},
	"koins":         {CompanyName: "Koscom (주식회사 코스콤)", Group: "Enterprise"},
	"connectwave":   {CompanyName: "ConnectWave", Group: "Enterprise"},
	"duruan":        {CompanyName: "Duruan", Group: "Enterprise"},
	"hyosungcdn":    {CompanyName: "Hyosung ITX", Group: "Enterprise"},
	"jndinfo":       {CompanyName: "JND Communication", Group: "Enterprise"},
	"kddikorea":     {CompanyName: "KDDI Korea", Group: "Enterprise"},
	"ktnet":         {CompanyName: "KTNET", Group: "Enterprise"},
	"vaan":          {CompanyName: "KX NexG", Group: "Enterprise"},
	"sejong":        {CompanyName: "Sejong Networks", Group: "Enterprise"},
	"signgate":      {CompanyName: "KICA (한국정보인증)", Group: "Enterprise"},
	"soop":          {CompanyName: "SOOP", Group: "Enterprise"},
	// --- Public ---
	"kreonet": {CompanyName: "KISTI (한국과학기술정보연구원)", Group: "Public"},
	"koren":   {CompanyName: "NIA (한국지능정보사회진흥원)", Group: "Public"},
	"edunet":  {CompanyName: "KERIS ((재)한국교육학술정보원)", Group: "Public"},
	"kren":    {CompanyName: "Korean Education Network (재단법인 한국교육정보화재단)", Group: "Public"},
	"gtp":     {CompanyName: "Gyeonggi Technopark ((재)경기테크노파크)", Group: "Public"},
	"iiac":    {CompanyName: "Incheon International Airport (인천국제공항공사)", Group: "Public"},
}
