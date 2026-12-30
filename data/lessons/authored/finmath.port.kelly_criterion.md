# Crescimento log-ótimo e o critério de Kelly

O critério de Kelly escolhe a fração da riqueza a ser apostada em uma aposta favorável repetida de modo que o logaritmo esperado da riqueza cresça o mais rápido possível. Maximizar o logaritmo esperado da riqueza equilibra o ganho potencial de uma aposta maior contra o risco de ruína e produz uma fração de crescimento ótimo que é positiva apenas quando a aposta tem vantagem positiva.

## Crescimento log-ótimo e apostas de Kelly: definição e hipóteses

Considere uma aposta binária repetida em que se aposta a fração $f\in[0,1]$ do banca atual. Com probabilidade $p\in(0,1)$ a aposta vence com odds líquidas $b>0$ por unidade apostada, de modo que a riqueza é multiplicada por $1+bf$; com probabilidade $1-p$ ela perde o valor apostado, de modo que a riqueza é multiplicada por $1-f$. A taxa de crescimento logarítmico por aposta é
$$g(f)=p\ln(1+bf)+(1-p)\ln(1-f).$$
A fração de Kelly maximiza $g(f)$ em $[0,1)$ e é
$$f^*=\frac{bp-(1-p)}{b}=p-\frac{1-p}{b}.$$
Se $f^*\le 0$, a ação ótima é não apostar nada, pois a aposta tem vantagem não positiva. Uma estratégia de Kelly fracionário aposta $kf^*$ com $0<k<1$, trocando parte da taxa de crescimento por menor volatilidade. A dedução supõe apostas repetidas independentes, $p$ e $b$ constantes e conhecidos, ausência de limite no tamanho da aposta, ausência de ruína antes que uma perda possa ser absorvida e utilidade logarítmica; as apostas são frações da banca atual, de modo que a riqueza cresce multiplicativamente e não aditivamente.

## Crescimento log-ótimo e apostas de Kelly: dedução e fórmulas centrais

Derive $g(f)$ em relação a $f$:
$$g'(f)=\frac{pb}{1+bf}-\frac{1-p}{1-f}.$$
Igualando $g'(f)=0$, obtém-se $pb(1-f)=(1-p)(1+bf)$, logo $pb-pbf=1-p+bpf-pbf$, portanto $pb-(1-p)=bf$ e $f^*=(pb-(1-p))/b$. A segunda derivada é $-p b^2/(1+bf)^2-(1-p)/(1-f)^2<0$, de modo que o ponto crítico é um máximo estrito. Em $f=0$, $g'(0)=pb-(1-p)$, que é o lucro esperado por unidade apostada; se este for não positivo, o máximo em $[0,1)$ ocorre em $f=0$. Substituindo $f^*$ em $g$, obtém-se a taxa de crescimento ótima, que é zero exatamente quando a vantagem é zero e positiva quando $pb>1-p$.

## Crescimento log-ótimo e apostas de Kelly: exemplo resolvido e casos-limite

Considere uma aposta com probabilidade de vitória $p=0,55$ e odds líquidas de 2 para 1. A fração de Kelly é
$$f^*=\frac{2(0,55)-0,45}{2}=\frac{0,65}{2}=0,325,$$
de modo que a aposta de crescimento ótimo é 32,50 por cento da banca. A taxa de crescimento logarítmico esperado nessa aposta é
$$g(f^*)=0,55\ln(1+2\times 0,325)+0,45\ln(1-0,325)=0,0986,$$
ou 9,86 por cento por aposta. O meio-Kelly aposta $0,5f^*=16,25$ por cento da banca e mantém uma taxa de crescimento positiva com menor volatilidade. Como verificação de fronteira, se $p=0,5$ com odds de 2 para 1, então $f^*=(1-0,5)/2=0,25$; se a vantagem cair para a probabilidade de equilíbrio $p=1/(1+b)=1/3$, a fórmula retorna $f^*=0$.

## Contraexemplo e armadilhas comuns

A afirmação de que apostar a banca inteira maximiza o crescimento da riqueza no longo prazo é falsa, e mesmo a afirmação de que isso maximiza a riqueza esperada confunde dois objetivos. Na mesma aposta com $p=0,55$ e $b=2$, apostar $f=1$ dá um multiplicador de riqueza esperado $1+0,65=1,65$, que supera o multiplicador esperado no Kelly pleno $1+0,325(0,65)=1,21$. No entanto, $f=1$ perde a banca inteira com probabilidade 0,45, de modo que o logaritmo da riqueza é $-\infty$ nesse evento e a taxa de crescimento logarítmico esperado é $-\infty$. O Kelly pleno em $f^*=0,325$ evita a ruína e maximiza o crescimento logarítmico esperado entre todas as apostas abaixo de um.

### Erro comum

Um erro comum é maximizar a riqueza esperada em vez do logaritmo esperado da riqueza, o que leva a apostar demais e à possível ruína. Outro erro é usar a probabilidade bruta $p$ como aposta ou esquecer que $f^*$ pode ser negativa quando as odds são desfavoráveis; uma fração de Kelly negativa significa que o lado oposto da aposta tem vantagem positiva, se disponível; caso contrário, a aposta correta é zero. Por fim, o Kelly fracionário multiplica $f^*$, não a banca, e supõe que as odds e a probabilidade da aposta permaneçam constantes ao longo das repetições.

## Conceitos relacionados

Esta aula se baseia em utilidade esperada, utilidade logarítmica e medidas de divergência da teoria da informação. Ela se conecta à otimalidade do crescimento de carteiras, à utilidade média-variância como aproximação local e à prática de gestão de risco de escalonar as apostas de Kelly para controlar drawdowns.
