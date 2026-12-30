# Valor em Risco da Cauda e perda esperada

O Valor em Risco da Cauda, também chamado de perda esperada, calcula a média das perdas na cauda além do limiar do Valor em Risco. Diferentemente do VaR, ele captura a severidade das perdas extremas e é subaditivo e coerente para distribuições contínuas. O TVaR é expresso como uma esperança condicional acima do VaR ou por meio de uma transformação stop-loss, e é uma medida padrão para capital regulatório e agregação de riscos.

## TVaR sob uma distribuição normal de perdas

Para uma perda $L$ e nível de confiança $\alpha\in(0,1)$, o Valor em Risco da Cauda é $\operatorname{TVaR}_\alpha(L)=\mathrm{E}[L\mid L>\operatorname{VaR}_\alpha(L)]$ para distribuições contínuas, com uma média generalizada nos átomos. Para uma perda normal com média $\mu$ e desvio padrão $\sigma$, $\operatorname{TVaR}_\alpha=\mu+\sigma\frac{\phi(z_\alpha)}{1-\alpha}$, onde $\phi$ é a densidade normal padrão. Com $\mu=100.000$, $\sigma=20.000$, $\alpha=0,95$ e $z=1,645$, $\phi(1,645)=0,103111$, então o TVaR é $100.000+20.000(0,103111/0,05)=100.000+41.244,32=141.244,32$.

## TVaR exponencial e excesso sem memória

Para uma perda exponencial com média $\theta$, a propriedade sem memória implica que, condicionada a exceder o VaR, o excesso tem média $\theta$. Portanto, $\operatorname{TVaR}_\alpha=\operatorname{VaR}_\alpha+\theta=-\theta\ln(1-\alpha)+\theta=\theta(1-\ln(1-\alpha))$. Com $\theta=1.000$ e $\alpha=0,95$, o TVaR é $1.000(1-(-2,995732))=1.000(3,995732)=3.995,73$. A diferença $\operatorname{TVaR}-\operatorname{VaR}=1.000=\theta$ é o excesso esperado acima do limiar, e o TVaR excede o VaR para todo $\alpha\in(0,1)$.

## Perda esperada de uma perda com dois pontos

A perda esperada também pode ser calculada diretamente a partir da distribuição das perdas acima do quantil. Para uma perda com dois pontos que é igual a 0 com probabilidade $p_0$ e $L$ com probabilidade $1-p_0$, suponha que o nível de confiança $\alpha$ seja menor que $p_0$. Então a cauda superior de $(1-\alpha)$ inclui o estado de perda com probabilidade condicional $(1-p_0)/(1-\alpha)$ e o estado zero caso contrário, de modo que $\operatorname{ES}_\alpha=(1-p_0)L/(1-\alpha)$. Com $p_0=0,95$, $L=100.000$ e $\alpha=0,90$, isso é $0,05(100.000)/0,10=50.000$. Aqui o VaR é zero porque $p_0>\alpha$, mas a perda esperada é positiva, ilustrando como a ES enxerga o risco de cauda que o VaR não capta.

## Definição e notação

Para uma variável aleatória de perda $L$ com média finita e nível de confiança $\alpha\in(0,1)$, o Valor em Risco da Cauda é definido por $\operatorname{TVaR}_\alpha(L)=\frac{1}{1-\alpha}\int_\alpha^1\operatorname{VaR}_q(L)\,dq$, equivalentemente a média da cauda superior do quantil de $(1-\alpha)$. Para distribuições contínuas com média finita, simplifica-se para $\mathrm{E}[L\mid L>\operatorname{VaR}_\alpha(L)]$; nos átomos, a definição por integral evita ambiguidade. Para perda normal com média $\mu$ e desvio padrão $\sigma>0$, $\operatorname{TVaR}_\alpha=\mu+\sigma\phi(z_\alpha)/(1-\alpha)$. Para perda exponencial com média $\theta>0$, $\operatorname{TVaR}_\alpha=\theta(1-\ln(1-\alpha))$. As fórmulas exigem nível de confiança válido e, para a forma condicional, ausência de complicações de massa no quantil.

## Hipóteses e escopo

- A variável aleatória de perda tem média finita e o nível de confiança $\alpha$ está estritamente entre zero e um.
- A definição por integral usando quantis é a definição geral; a forma de esperança condicional aplica-se diretamente para distribuições contínuas com densidade estritamente positiva no quantil.
- A fórmula normal usa o quantil unilateral correspondente $z_\alpha$ e a densidade normal padrão $\phi$.
- A fórmula exponencial usa a ausência de memória e média constante $\theta$, e exige especificamente uma distribuição de perda exponencial.

## Dedução

Partindo da integral do quantil, substitua $q=\Phi((x-\mu)/\sigma)$ para uma perda normal. Então $\operatorname{VaR}_q=\mu+\sigma z_q$ e $dq=\phi(z_q)\,dz_q$, de modo que a média da cauda se torna $\frac{1}{1-\alpha}\int_{z_\alpha}^\infty(\mu+\sigma z)\phi(z)\,dz$. O termo constante contribui com $\mu$; usando $\int_{z_\alpha}^\infty z\phi(z)\,dz=\phi(z_\alpha)$, obtém-se o termo extra $\sigma\phi(z_\alpha)/(1-\alpha)$. Para perda exponencial, $\mathrm{E}[L\mid L>x]=x+\theta$ pela ausência de memória, e $x=\operatorname{VaR}_\alpha=-\theta\ln(1-\alpha)$, resultando em $\theta(1-\ln(1-\alpha))$. Para a perda com dois pontos com $p_0>\alpha$, o VaR é zero e a integral da cauda superior é $\frac{1}{1-\alpha}\int_\alpha^1\operatorname{VaR}_q\,dq$; o quantil é zero para $q\le p_0$ e $L$ para $q>p_0$, para $q>p_0$, $\operatorname{VaR}_q=L$, então a integral é $\int_\alpha^1 \operatorname{VaR}_q\,dq=\int_{p_0}^1 L\,dq=L(1-p_0)$; dividindo por $1-\alpha$ obtém-se $(1-p_0)L/(1-\alpha)$.

## Exemplo resolvido

Exemplo normal: $\mu=100.000$, $\sigma=20.000$, $\alpha=0,95$ e $z=1,645$ dão $\phi(1,645)=0,103111$ e $\operatorname{TVaR}_{0,95}=100.000+20.000(0,103111/0,05)=100.000+41.244,32=141.244,32$. Exemplo exponencial: $\theta=1.000$ e $\alpha=0,95$ dão $\operatorname{TVaR}_{0,95}=1.000(1+2,995732)=3.995,73$, enquanto $\operatorname{VaR}_{0,95}=2.995,73$, então a diferença é $\theta=1.000$. Exemplo com dois pontos: $p_0=0,95$, $L=100.000$ e $\alpha=0,90$ dão $(0,05)(100.000)/0,10=50.000$. Como verificação, quando $\alpha\to1$ o TVaR normal aproxima-se de $\mu+\sigma\cdot\frac{0}{0}$ em um sentido limite crescendo como $\sigma\sqrt{2\ln(1/(1-\alpha))}$, e o TVaR exponencial cresce como $\theta\ln(1/(1-\alpha))$.

## Contraexemplo

Se o nível de confiança $\alpha$ for maior ou igual a $p_0$ na perda com dois pontos com probabilidade do estado zero $p_0$, a fórmula $(1-p_0)L/(1-\alpha)$ deixa de se aplicar porque o VaR já é positivo. Por exemplo, com $p_0=0,80$, $L=100.000$ e $\alpha=0,90$, a cauda superior de 10 por cento contém apenas o estado de perda, então $\operatorname{VaR}_{0,90}=L$ e $\operatorname{ES}_{0,90}=L=100.000$, e não $(0,20)(100.000)/0,10=200.000$. A fórmula supunha $\alpha<p_0$ de modo que o estado zero estivesse dentro da região da cauda e a média condicional misturasse zero e $L$. Outra falha é usar a definição de esperança condicional em uma distribuição com um átomo exatamente no VaR sem especificar como o átomo é dividido; a definição por integral do quantil resolve isso, enquanto uma média condicional ingênua pode ser ambígua.

## Erro comum

Um erro comum é escrever o TVaR exponencial como $-\theta\ln(1-\alpha)$ sem adicionar $\theta$, o que reporta o VaR em vez do TVaR. Outro erro é usar o quantil bilateral $z=1,96$ dentro da fórmula da densidade normal para o TVaR de 95 por cento, quando a fórmula unilateral exige $z=1,645$ e $1-\alpha=0,05$. Os estudantes também confundem a perda esperada com a variância ou com o desvio padrão das perdas de cauda; a ES é um valor monetário que mede a perda esperada de cauda, não uma medida de dispersão. Por fim, na fórmula com dois pontos, esquecer a condição $\alpha<p_0$ pode produzir uma ES maior que a perda máxima possível $L$.

## Conceitos relacionados

Esta aula baseia-se na medida de capital por quantil do Valor em Risco. Ela fornece a base para os axiomas de Artzner e as medidas de risco coerentes.
