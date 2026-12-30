# Teorema de Bézout

O teorema de Bézout é a contagem fundamental de interseções para curvas projetivas planas. Ele afirma que duas curvas projetivas de graus m e n sem componente comum se encontram em exatamente mn pontos contados com multiplicidade sobre um corpo algebricamente fechado. O teorema ilustra por que a completude projetiva importa: retas afins paralelas que nunca se encontram no plano se encontram uma vez no infinito na completude projetiva.

## Definições e hipóteses

Seja $k$ um corpo algebricamente fechado e sejam $F,G\in k[x_0,x_1,x_2]$ polinômios homogêneos de graus $m$ e $n$. Uma curva projetiva plana é o conjunto de zeros $C_F=V_h(F)\subset\mathbb{P}^2_k$ onde $F$ é livre de quadrados.

**Definição.** A multiplicidade de interseção $I_P(C_F,C_G)$ em um ponto $P\in C_F\cap C_G$ é a dimensão sobre $k$ do anel local $\mathcal{O}_{\mathbb{P}^2,P}/(F,G)$. Equivalentemente, é o comprimento do quociente do anel local em $P$ pelo ideal gerado pelas equações locais das duas curvas. O teorema exige que $F$ e $G$ não compartilhem nenhum fator homogêneo irredutível, de modo que a interseção seja finita.

**Teorema (Bézout).** Se $F$ e $G$ não têm componente comum, então
$$\sum_{P\in C_F\cap C_G} I_P(C_F,C_G)=\deg(F)\deg(G)=mn.$$
Em particular, $C_F$ e $C_G$ se encontram em pelo menos um ponto sobre um corpo algebricamente fechado e em no máximo $mn$ pontos distintos.

## Teorema e demonstração

**Esboço da demonstração.** Escolha uma reta $L$ que evite todos os pontos de interseção e não esteja contida em nenhuma das curvas; após uma mudança projetiva de coordenadas, tome $L=\{x_2=0\}$. Desomogeneíze para $x_2=1$, obtendo polinômios afins $f(x,y),g(x,y)$ de graus totais no máximo $m,n$. Os pontos de interseção correspondem a raízes comuns no plano afim. O resultante $\operatorname{Res}_y(f,g)$ é um polinômio homogêneo na variável $x$ cujo grau é no máximo $mn$, e suas raízes com multiplicidade registram as multiplicidades de interseção pela fórmula do comprimento da álgebra local. Como $f$ e $g$ não têm fator comum, o resultante não é identicamente nulo e tem exatamente $mn$ raízes projetivas contadas com multiplicidade. Os pontos na reta no infinito escolhida se anulam pela escolha de $L$, de modo que todas as interseções são contabilizadas. Essa derivação transforma a contagem de interseções projetivas em um cálculo de grau de um resultante univariado.

A multiplicidade em uma interseção transversal é um, enquanto a tangência aumenta a multiplicidade sem alterar o total $mn$.

## Exemplo resolvido e casos de falha

**Exemplo resolvido.** Em $\mathbb{P}^2_{\mathbb{C}}$, seja $L=V(x_1)$ a reta de grau 1 e seja $C=V(x_0^2+x_1^2-x_2^2)$ uma cônica lisa de grau 2. Substituindo $x_1=0$ na equação da cônica, obtemos $x_0^2-x_2^2=0$, logo $x_0=x_2$ ou $x_0=-x_2$. Os dois pontos de interseção distintos são $[1:0:1]$ e $[1:0:-1]$, cada um transversal com multiplicidade um, e o total é $1\cdot 2=2$, o que confirma o teorema de Bézout.

**Contraexemplo.** Duas retas afins $y=0$ e $y=1$, ambas de grau 1, não têm ponto comum em $\mathbb{A}^2$, de modo que a contagem afim ingênua $1\cdot1=1$ falha. Seus fechos projetivos em $\mathbb{P}^2$ são $x_1=0$ e $x_1=x_0$, que se intersectam no único ponto no infinito $[0:1:0]$ com multiplicidade um. Por outro lado, se as duas curvas compartilham uma componente, como as duas retas em $V(x_0x_1)$ e $V(x_0x_2)$ que compartilham $V(x_0)$, a interseção é infinita e a fórmula da soma finita de Bézout não se aplica.

**Erro comum.** Os estudantes frequentemente afirmam que duas curvas de graus $m$ e $n$ se encontram em exatamente $mn$ pontos distintos. O teorema conta a multiplicidade de interseção, de modo que a tangência contribui com um ponto de multiplicidade maior. A reta no infinito $x_0=0$ encontra a parábola $x_1^2-x_0x_2=0$ apenas em $[0:0:1]$, com multiplicidade de interseção 2, enquanto $m n=2$. Assim, os pontos de interseção distintos podem ser menos que $mn$.

## Conceitos relacionados

Esta lição se baseia em variedades projetivas, polinômios homogêneos e curvas. Ela dá suporte à multiplicidade de interseção, às fórmulas de gênero e ao estudo de curvas planas e sistemas lineares.
