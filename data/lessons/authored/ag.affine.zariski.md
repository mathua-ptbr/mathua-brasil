# Topologia de Zariski no espaço afim

A topologia de Zariski declara que os conjuntos de anulamento de polinômios são fechados. Ela é muito mais grosseira do que a topologia euclidiana sobre corpos típicos, porque todo conjunto aberto não vazio é enorme e dois pontos distintos não podem ser separados por abertos disjuntos em um espaço de dimensão positiva. O caso de corpo finito é uma exceção marcante: os pontos disponíveis são finitos, de modo que a topologia induzida se torna discreta e contar conjuntos fechados é um genuíno exercício combinatório.

## Definições e hipóteses

Em $\mathbb{A}^n_k$ a topologia de Zariski tem conjuntos fechados $V(I)$ para ideais $I\subset k[x_1,\dots,x_n]$. Um aberto principal é
$$D(f) = \{P\in k^n : f(P)\neq 0\} = \mathbb{A}^n_k\setminus V(f).$$
Os conjuntos $D(f)$ formam uma base da topologia de Zariski porque $D(f)\cap D(g)=D(fg)$ e $\mathbb{A}^n_k\setminus V(I)=\bigcup_{f\in I}D(f)$.

**Definição.** Para um subconjunto $A\subset \mathbb{A}^n_k$ o fecho $\overline{A}$ é o menor conjunto fechado de Zariski que contém $A$, logo
$$\overline{A}=V(I(A)),\qquad I(A)=\{f\in k[x_1,\dots,x_n]: f(P)=0 \text{ para todo } P\in A\}.$$
Um conjunto fechado não vazio é irredutível quando não é a união de dois subconjuntos fechados próprios. Um ponto é fechado quando é igual a $V(\mathfrak{m}_P)$ com $\mathfrak{m}_P=(x_1-a_1,\dots,x_n-a_n)$.

## Teorema e demonstração

**Teorema.** Seja $k$ um corpo algebricamente fechado. Os subconjuntos fechados próprios da reta afim $\mathbb{A}^1_k$ são exatamente os subconjuntos finitos. Portanto, um subconjunto aberto não vazio de $\mathbb{A}^1_k$ é cofinito e a topologia de Zariski não é de Hausdorff.

**Esboço da demonstração.** Se $f\in k[x]$ é um polinômio não nulo, ele tem apenas um número finito de raízes, porque $k$ é um corpo e, portanto, um domínio de integridade. Assim, $V(f)$ é finito. Reciprocamente, se $F=\{a_1,\dots,a_r\}\subset k$ é finito, então $F=V\bigl(\prod_{i=1}^r(x-a_i)\bigr)$ é fechado. Dois conjuntos abertos não vazios distintos são cofinitos e, portanto, se intersectam em um conjunto não vazio, o que descarta uma separação de Hausdorff. Essa dedução se apoia na propriedade de corpo algebricamente fechado apenas para manter todas as raízes em $k$, e estabelece a classificação cofinita.

Quando $k=\mathbb{F}_q$ é finito, o polinômio $x^q-x$ se anula em todo elemento de $\mathbb{F}_q$, mas não é o polinômio nulo para $q>1$. A avaliação nos pontos, portanto, perde informação sobre o ideal, e todo subconjunto dos $q$ pontos é fechado porque é finito.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Sobre $\mathbb{F}_5$ a reta afim tem cinco pontos. Todo subconjunto desses cinco pontos é finito e, portanto, ocorre como conjunto de zeros de um produto de fatores lineares, de modo que todo subconjunto é fechado. O número de subconjuntos fechados é $2^5=32$. Para o polinômio $f(x)=x^2-1$ as raízes em $\mathbb{F}_5$ são 1 e $4=-1$, logo $V(f)=\{1,4\}$ e o aberto principal $D(f)$ contém os 3 pontos restantes 0, 2, 3.

**Contraexemplo.** A afirmação de que todo espaço topológico irredutível é de Hausdorff falha de modo dramático para a topologia de Zariski em $\mathbb{A}^1_{\mathbb{C}}$. O espaço é irredutível porque a interseção de dois conjuntos abertos não vazios é não vazia, mas pontos distintos não podem ser separados por vizinhanças abertas disjuntas.

**Erro comum.** Sobre um corpo finito, às vezes se supõe que $x^q-x=0$ como polinômio, porque ele se anula em todo elemento do corpo. Isso confunde uma função com um polinômio: $V(x^q-x)$ é todo o $\mathbb{F}_q$, mas o ideal $(x^q-x)$ não é o ideal unitário. Os conjuntos fechados são determinados pelo anulamento ponto a ponto, enquanto a igualdade de ideais preserva a identidade polinomial.

## Conceitos relacionados

Esta aula se apoia nos conjuntos algébricos afins. Ela dá suporte a anéis de coordenadas, ao Nullstellensatz de Hilbert e às variedades projetivas, onde pontos fechados e densidade de Zariski desempenham os mesmos papéis.
