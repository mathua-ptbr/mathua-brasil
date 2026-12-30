# Transformações naturais

Uma transformação natural compara dois funtores com a mesma origem e o mesmo destino, atribuindo um morfismo componente em cada objeto, sujeita aos quadrados de naturalidade para todo morfismo. É a noção categórica de uma família que preserva estrutura e o morfismo em uma categoria de funtores. Esta aula define transformações naturais, conta-as em categorias discretas e funtores constantes e prova sua lei de composição vertical.

## Definição e notação

Sejam $F,G:\mathcal{C}\to\mathcal{D}$ funtores. Uma **transformação natural** $\alpha:F\Rightarrow G$ atribui a cada objeto $x$ de $\mathcal{C}$ um morfismo $\alpha_x:F(x)\to G(x)$ em $\mathcal{D}$ tal que, para todo morfismo $f:x\to y$ em $\mathcal{C}$, o quadrado de naturalidade comuta: $G(f)\circ\alpha_x=\alpha_y\circ F(f)$. Os morfismos $\alpha_x$ são as **componentes** de $\alpha$. Se todo $\alpha_x$ é um isomorfismo, $\alpha$ é um isomorfismo natural.

## Componentes e quadrados de naturalidade

Uma transformação natural é um dado mais uma equação. Na categoria dos conjuntos, se $F$ e $G$ são funtores a partir de uma categoria discreta com $n$ objetos, não há morfismos além das identidades, então a naturalidade não impõe condição alguma e uma transformação natural é simplesmente uma escolha independente de função $F(i)\to G(i)$ em cada objeto. Se $F(i)$ tem tamanho $a$ e $G(i)$ tem tamanho $b$, há $b^a$ escolhas por objeto e, portanto, $b^{an}$ transformações naturais no total.

## Transformações naturais a partir de funtores constantes

Sejam $\Delta_A$ e $\Delta_B$ os funtores constantes de uma categoria $\mathcal{C}$ para conjuntos, com valores constantes $A$ e $B$. Uma transformação natural $\eta:\Delta_A\Rightarrow\Delta_B$ tem componentes $\eta_x:A\to B$ para todos os objetos $x$. Para qualquer morfismo $f:x\to y$, a naturalidade dá $\eta_y=1_B\circ\eta_y=\eta_x\circ1_A=\eta_x$, logo todas as componentes são iguais. Assim, uma transformação natural é determinada por uma única função $A\to B$ e há $|B|^{|A|}$ delas.

## Transformações naturais em categorias discretas com destinos em cadeia

Seja $D$ a categoria discreta com $n$ objetos e $C$ a categoria fina de uma cadeia com $m$ elementos. Para funtores $F,G:D\to C$, uma transformação natural $\alpha:F\Rightarrow G$ existe exatamente quando $F(i)\le G(i)$ em todo objeto $i$, pois então há um único morfismo componente $F(i)\to G(i)$. Um par de valores em um objeto com $f\le g$ tem $m(m+1)/2$ escolhas e os $n$ objetos escolhem independentemente, então o número de pares ordenados $(F,G)$ que admitem uma transformação natural é $(m(m+1)/2)^n$.

## Teorema e esboço de prova

**Proposição.** Transformações naturais compõem-se vertical e horizontalmente e essa composição é associativa, com transformações identidade.

- Prova. Dados $\alpha:F\Rightarrow G$ e $\beta:G\Rightarrow H$, defina $(\beta\circ\alpha)_x=\beta_x\circ\alpha_x$ para cada objeto $x$. Para um morfismo $f:x\to y$, a naturalidade de $\alpha$ e $\beta$ dá $H(f)\circ\beta_x\circ\alpha_x=\beta_y\circ G(f)\circ\alpha_x=\beta_y\circ\alpha_y\circ F(f)$, logo a composta é natural. A associatividade decorre da associatividade dos morfismos em $\mathcal{D}$ e a transformação identidade tem componentes $1_{F(x)}$. A composição horizontal de transformações naturais com funtores verifica-se de modo análogo, usando a naturalidade sobre os morfismos componentes.

## Exemplo resolvido

Na categoria discreta com 3 objetos, suponha que $F$ atribui um conjunto de 2 elementos a cada objeto e $G$ atribui um conjunto de 4 elementos a cada objeto. Uma componente em um objeto é uma função de um conjunto de 2 elementos para um conjunto de 4 elementos, com $4^2=16$ escolhas. A independência dá $16^3=4096$ transformações naturais. Seja $D$ discreta com 4 objetos e $C$ uma cadeia com 3 elementos. O número de pares ordenados de funtores que admitem uma transformação natural é $(3\cdot4/2)^4=6^4=1296$.

## Contraexemplo e erro comum

O quadrado de naturalidade não é automático. Sejam $F=G$ o funtor identidade em $\mathbf{Set}$ e defina $\alpha_X:X\to X$ como a identidade para todo conjunto $X$, exceto $X=\{0,1\}$, em que $\alpha_X$ troca 0 e 1. Para a função $f:\{*\}\to\{0,1\}$ com $f(*)=0$, a naturalidade exige $\alpha_{\{0,1\}}(f(*))=f(\alpha_{\{*\}}(*))$, o que diz $1=0$. Assim, essa família de componentes não é uma transformação natural.

### Erro comum

Um erro comum é especificar apenas as componentes $\alpha_x$ e esquecer de verificar os quadrados de naturalidade para todos os morfismos. A naturalidade é uma condição universal sobre todos os morfismos da origem, não apenas sobre os objetos. Em uma categoria discreta ela acaba sendo vazia, o que torna esse caso de teste enganoso para categorias gerais.

## Conceitos relacionados

Esta aula se apoia em funtores covariantes. Ela conduz a isomorfismos naturais, categorias de funtores, o lema de Yoneda e a unidade e a counidade de uma adjunção.
