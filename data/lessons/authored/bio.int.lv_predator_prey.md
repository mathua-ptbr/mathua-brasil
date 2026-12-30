# Oscilações predador-presa de Lotka-Volterra

O modelo predador-presa de Lotka-Volterra acopla o crescimento da presa ao consumo pelo predador e o crescimento do predador à alimentação. Ele conserva uma combinação não linear das abundâncias de presas e predadores, de modo que as soluções ficam sobre curvas fechadas em torno de um equilíbrio neutramente estável. O modelo explica por que predador e presa podem oscilar fora de fase sem qualquer forçamento sazonal externo.

## Hipóteses do modelo

Seja $N(t)>0$ a densidade de presas e $P(t)>0$ a densidade de predadores. As presas crescem exponencialmente à taxa $r>0$ na ausência de predadores e são consumidas a uma taxa de ataque per capita $aNP$. Os predadores convertem presas em novos predadores com coeficiente $c>0$ e morrem a uma taxa per capita $m>0$. As equações são $dN/dt=rN-aNP$ e $dP/dt=cNP-mP$. Não há capacidade de suporte, tempo de manipulação nem saciação do predador.

## Dedução

### Equações predador-presa de Lotka-Volterra

O modelo consiste em $\frac{dN}{dt}=rN-aNP$ e $\frac{dP}{dt}=cNP-mP$. O termo $aNP$ é uma taxa de encontro bilinear de ação de massas. Igualando $dP/dt=0$ com $P>0$, obtém-se $cN-m=0$ e o equilíbrio de presas $N^*=m/c$. Igualando $dN/dt=0$ com $N>0$, obtém-se $r-aP=0$ e o equilíbrio de predadores $P^*=r/a$. O único equilíbrio interior é $(N^*,P^*)$. Em $N=0$ e $P=0$ as populações permanecem nulas, de modo que os eixos são invariantes, mas não biologicamente estáveis para pequenas perturbações positivas de presas quando os predadores estão ausentes.

## Equilíbrios e a quantidade conservada

Divida a equação do predador pela equação da presa após separar as variáveis. De $dP/dt=P(cN-m)$ e $dN/dt=N(r-aP)$ obtemos $\frac{cN-m}{N}dN=\frac{r-aP}{P}dP$ após multiplicar adequadamente. Mais diretamente, $\frac{d}{dt}\ln N = r-aP$ e $\frac{d}{dt}\ln P = cN-m$. As trajetórias ortogonais mostram que a quantidade $H(N,P)=cN-m\ln N+aP-r\ln P$ é constante ao longo das soluções, pois $H_N=c-m/N$ e $H_P=a-r/P$, de modo que $H_N\dot N+H_P\dot P=(c-m/N)(rN-aNP)+(a-r/P)(cNP-mP)=0$. As curvas de nível de $H$ são curvas fechadas em torno do mínimo em $(N^*,P^*)$ para valores iniciais positivos, logo as soluções são periódicas.

## Período de oscilação de pequena amplitude

Próximo ao equilíbrio, escreva $N=N^*+u$ e $P=P^*+v$ com $u$ e $v$ pequenos. Substituindo nas equações e mantendo os termos lineares, obtém-se $\dot u=-aN^*v=-(am/c)v$ e $\dot v=cP^*u=(cr/a)u$. A matriz jacobiana é $\begin{pmatrix}0&-am/c\\cr/a&0\end{pmatrix}$ com traço zero e determinante $rm>0$, de modo que os autovalores são $\pm i\sqrt{rm}$. O período de pequena amplitude é $T=2\pi/\sqrt{rm}$, que depende da taxa de crescimento das presas $r$ e da mortalidade dos predadores $m$, mas não dos coeficientes de ataque $a$ ou $c$. Valores maiores de $r$ ou de $m$ produzem ciclos mais rápidos.

## Exemplo resolvido

Tome $r=0.5$, $a=0.02$, $c=0.01$ e $m=0.2$. Então $N^*=m/c=0.2/0.01=20$ e $P^*=r/a=0.5/0.02=25$. Em $(N,P)=(10,10)$ a taxa de presas é $0.5\cdot 10-0.02\cdot 10\cdot 10=5-2=3$ presas por unidade de tempo e a taxa de predadores é $0.01\cdot 10\cdot 10-0.2\cdot 10=1-2=-1$ predador por unidade de tempo, de modo que a trajetória se move para a direita e para baixo. O período de pequena amplitude é $T=2\pi/\sqrt{0.5\cdot 0.2}=2\pi/\sqrt{0.1}\approx 19.87$ unidades de tempo.

## Contraexemplo e limitações

O modelo prevê ciclos neutros com amplitude fixada pelas condições iniciais, o que é estruturalmente frágil: acrescentar autolimitação das presas, saciação do predador ou colheita transforma o centro em uma espiral estável ou instável. Ele também exige populações positivas, pois as equações são indefinidas ou perdem significado biológico para densidades negativas. A fórmula linear do período aplica-se apenas a oscilações infinitesimalmente pequenas; oscilações grandes em torno do centro não linear têm períodos mais longos e não são dadas por $2\pi/\sqrt{rm}$.

### Erro comum

Os estudantes frequentemente concluem que o próprio equilíbrio oscila porque os autovalores são puramente imaginários. O equilíbrio é um ponto fixo; as órbitas próximas são curvas fechadas que o circundam. Outro erro é igualar os nascimentos de predadores e presas entre si, em vez de igualar cada taxa a zero. Por fim, podem pensar que o período depende dos coeficientes de encontro $a$ e $c$, mas o período linear depende apenas de $rm$.

## Conceitos relacionados

Esta aula se apoia no crescimento exponencial e em sistemas autônomos bidimensionais. Ela conduz às respostas funcionais de Holling, aos ciclos-limite de Rosenzweig-MacArthur e aos modelos SIR.
