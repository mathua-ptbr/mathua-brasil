# A gaussiana maximiza a entropia diferencial

Entre todas as distribuições contínuas com variância fixa, a gaussiana tem a maior entropia diferencial. Sob restrições de suporte ou de momentos, a distribuição maximizadora muda para a uniforme, a exponencial ou outro membro da família exponencial.

## Entropia máxima sob restrição de variância

Seja $X$ com média $\mu$ e variância $\sigma^2$ e seja $g$ a densidade gaussiana com a mesma média e variância. Então
$$h(X)\le \tfrac12\log_2(2\pi e\sigma^2),$$
com igualdade se e somente se $X$ é gaussiana quase certamente. A demonstração calcula a divergência KL $D(f\Vert g)\ge 0$. Como $\log_2 g(x)$ é uma função quadrática de $x$ e $f$ tem os mesmos dois primeiros momentos que $g$,
$$\int f\log_2 g=\int g\log_2 g=-h(g).$$
Assim, $0\le D(f\Vert g)=-h(f)-\int f\log_2 g=h(g)-h(f)$.

## Entropia máxima sob restrições de suporte

Se $X$ está confinada a um intervalo $[a,b]$, então $h(X)\le\log_2(b-a)$ com igualdade para a distribuição uniforme. Isso decorre do mesmo argumento de entropia relativa com $g$ uniforme no intervalo, pois $\log_2 g$ é constante ali e a restrição tem probabilidade total igual a um. Se $X\ge 0$ e $\mathbb E[X]=\mu$, então $h(X)\le\log_2(e\mu)$ com igualdade para a densidade exponencial de média $\mu$. Para variáveis aleatórias de valores inteiros com suporte nos inteiros não negativos e média $\mu$, a maximizadora é a geométrica com entropia $(1+\mu)\log_2(1+\mu)-\mu\log_2\mu$.

## Divergência KL e geometria da entropia relativa

Os princípios de entropia máxima são instâncias da projeção de informação: minimizar $D(f\Vert g_0)$ sobre um conjunto de densidades sujeitas a restrições de momentos produz uma densidade da forma da família exponencial $g(x)\propto g_0(x)\exp(\sum_i\lambda_i T_i(x))$. A gaussiana com média e variância fixas, a exponencial com média fixa em $\mathbb R_+$ e a uniforme em um intervalo limitado são todas dessa forma com medidas de referência e restrições adequadas. O problema dual é maximizar a entropia diretamente sobre a classe restrita.

## Dedução

Seja $g$ a densidade gaussiana com a mesma média e variância que $f$. Como $\log_2 g(x)$ é quadrática em $x$ e $f$ tem os mesmos dois primeiros momentos que $g$, $\int f\log_2 g=\int g\log_2 g=-h(g)$. A desigualdade de Gibbs então fornece
$$0\le D(f\Vert g)=-h(f)-\int f\log_2 g=h(g)-h(f),$$
logo $h(f)\le h(g)=\tfrac12\log_2(2\pi e\sigma^2)$ com igualdade apenas quando $f=g$. O mesmo argumento de entropia relativa com a densidade uniforme em $[a,b]$ ou a densidade exponencial em $[0,\infty)$ fornece os máximos com restrição de suporte.

## Exemplo resolvido

Uma variável gaussiana com variância 9 tem entropia diferencial
$$h=\tfrac12\log_2(2\pi e\cdot9)=\tfrac12\log_2(18\pi e)=3.632058\text{ bits}.$$
Uma variável de Laplace com escala $b$ tem variância $2b^2$, então igualar a variância 9 exige $b=3/\sqrt2$ e fornece entropia
$$h=\log_2(2eb)=\log_2(3\sqrt2\,e)=3.527658\text{ bits}.$$
A gaussiana excede o valor da Laplace em $3.632058-3.527658=0.104400$ bits, tendo a mesma variância, o que confirma o teorema da entropia máxima. Para a restrição de suporte, uma variável uniforme em $[0,8]$ tem $h=3$ bits, que é o máximo possível para qualquer densidade com suporte nesse intervalo de comprimento 8.

## Contraexemplo

O limitante gaussiano exige a restrição de variância. Sem qualquer restrição sobre variância ou suporte, a entropia diferencial é ilimitada: a distribuição uniforme em $[0,L]$ tem entropia $\log_2 L$, que tende ao infinito quando $L\to\infty$. Com uma restrição de suporte, a gaussiana também não é a maximizadora. Em $[0,8]$, a distribuição uniforme atinge 3 bits, enquanto uma gaussiana truncada no mesmo intervalo tem estritamente menos de $\log_2 8$ bits, pois sua densidade não é constante.

### Erro comum

Um erro comum é afirmar que a gaussiana maximiza a entropia diferencial sobre todas as distribuições contínuas sem mencionar a hipótese de variância fixa. Outro erro é comparar entropias de distribuições com variâncias ou suportes diferentes e concluir que a maximização gaussiana falha. O teorema compara distribuições com os mesmos dois primeiros momentos e equivale ao limitante da potência de entropia sob restrição de variância.

## Conceitos relacionados

Esta aula se baseia em entropia diferencial e divergência KL e leva à quantização, à capacidade do canal AWGN e à desigualdade da potência de entropia.
