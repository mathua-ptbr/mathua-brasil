# Feixes e colagem

Um feixe é um pré-feixe cujas seções locais determinam as seções globais e cujas seções locais compatíveis sempre colam de forma única. O axioma de feixe formaliza a ideia de que dados locais podem ser montados sem ambiguidade. Feixes importantes em geometria incluem o feixe de funções regulares sobre uma variedade, feixes constantes e feixes arranha-céu suportados em um ponto.

## Definições e hipóteses

Seja $X$ um espaço topológico. Um feixe de conjuntos (ou de grupos abelianos ou de anéis) é um pré-feixe $\mathcal{F}$ tal que, para toda cobertura aberta $U=\bigcup_{i\in I}U_i$:
1. Localidade: se $s,t\in\mathcal{F}(U)$ satisfazem $s|_{U_i}=t|_{U_i}$ para todo $i$, então $s=t$.
2. Colagem: se $s_i\in\mathcal{F}(U_i)$ com $s_i|_{U_i\cap U_j}=s_j|_{U_i\cap U_j}$ para todos $i,j$, então existe um único $s\in\mathcal{F}(U)$ com $s|_{U_i}=s_i$.

**Definição.** Um morfismo de feixes $\varphi:\mathcal{F}\to\mathcal{G}$ é um morfismo de pré-feixes. Seu núcleo é o feixe $U\mapsto\ker(\varphi_U)$ e seu conúcleo é a feixificação de $U\mapsto\operatorname{coker}(\varphi_U)$. Uma sequência de feixes de grupos abelianos é exata quando é exata em cada talo; equivalentemente, núcleos e imagens coincidem como feixes, e não apenas seção a seção.

O feixe de funções regulares $\mathcal{O}_X$ sobre uma variedade associa a um aberto $U$ as funções regulares $U\to k$ e tem aplicações de restrição dadas pela restrição de funções. Em um espaço discreto, a condição de feixe se reduz a escolhas independentes sobre os pontos.

## Teorema e demonstração

**Teorema.** Seja $\mathcal{F}$ um feixe sobre um espaço topológico $X$. Então:
1. $\mathcal{F}(\emptyset)$ é um conjunto unitário (ou o objeto nulo em uma categoria aditiva).
2. As seções de $\mathcal{F}$ sobre uma união disjunta de abertos se decompõem como um produto: $\mathcal{F}(U\sqcup V)\cong\mathcal{F}(U)\times\mathcal{F}(V)$.
3. Se $U=\bigcup_i U_i$ e cada seção $s_i$ é especificada de forma compatível, a seção colada $s$ é única.
4. Um morfismo de feixes de grupos abelianos é um isomorfismo se e somente se induz um isomorfismo em cada talo.

**Esboço da demonstração.** Aplique a localidade à cobertura vazia do aberto vazio para ver que duas seções quaisquer de $\mathcal{F}(\emptyset)$ coincidem, o que dá a unicidade; a colagem sobre a família vazia fornece a existência da única seção vazia. Para $U,V$ disjuntos, a incompatibilidade em $U\cap V=\emptyset$ é vazia, então a colagem fornece uma aplicação $\mathcal{F}(U)\times\mathcal{F}(V)\to\mathcal{F}(U\sqcup V)$ cuja inversa é a restrição, o que produz a decomposição em produto. A unicidade das seções coladas é a localidade. Para isomorfismos talo a talo, a injetividade e a sobrejetividade de um morfismo de feixes são propriedades locais sobre abertos, e uma inversa local seção a seção cola pelo axioma de feixe porque a inversa é localmente única. Essa dedução mostra que feixes são objetos locais e que os talos detectam a igualdade de morfismos.

Em um espaço discreto finito com $n$ pontos e talos de tamanho $k$, a fórmula do produto iterada dá $k^n$ seções globais, o que corresponde a escolhas independentes nos pontos.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Seja $X=\{p,q\}$ um espaço discreto com dois pontos e seja $\mathcal{F}$ um feixe de conjuntos com $\mathcal{F}(\{p\})=A$, $\mathcal{F}(\{q\})=B$ e talos de tamanhos $k_1,k_2$. Então a condição de feixe força $\mathcal{F}(X)\cong A\times B$. Se $k_1=3$ e $k_2=4$, então $|\mathcal{F}(X)|=3\cdot4=12$. Todo par de seções locais em $\{p\}$ e $\{q\}$ cola de forma única porque a interseção é vazia, e há 12 desses pares.

**Contraexemplo.** O pré-feixe das funções contínuas reais limitadas em $\mathbb{R}$ com a restrição usual não é um feixe. Cubra $\mathbb{R}$ pelos intervalos abertos $U_n=(n-1,n+1)$ para $n\in\mathbb{Z}$ e seja $f_n(x)=x$ em cada $U_n$. Cada $f_n$ é limitada no intervalo limitado $U_n$ porque $|x|\le |n|+1$ ali. As restrições coincidem em toda interseção $U_m\cap U_n$ porque ambas são iguais à função $x$. Uma seção global colada teria de ser uma função contínua limitada em $\mathbb{R}$ que se restringe a $x$ em cada $U_n$, logo igual a $x$ em toda parte, o que é ilimitada. Assim, seções locais limitadas compatíveis não colam em uma seção global limitada.

**Erro comum.** Um estudante pode tratar a sobrejetividade de feixes como sobrejetividade seção a seção. Um morfismo de feixes $\varphi:\mathcal{F}\to\mathcal{G}$ é sobrejetor quando cada talo é sobrejetor, o que significa que toda seção local de $\mathcal{G}$ se levanta apenas após encolher seu domínio, não necessariamente no aberto original. A sequência exata é medida pela cohomologia, e $H^1$ pode obstruir o levantamento de uma seção global a uma seção global de $\mathcal{F}$.

## Conceitos relacionados

Esta aula se apoia em pré-feixes. Ela leva a talos, feixificação, espaços anelados, esquemas e cohomologia de feixes, onde as obstruções do local para o global são medidas.
