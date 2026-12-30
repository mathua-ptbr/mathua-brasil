# Variedades irredutíveis e componentes

Variedades irredutíveis são os blocos de construção da geometria algébrica afim, análogas aos fatores primos na aritmética. Um conjunto fechado é irredutível quando não pode ser dividido em duas partes fechadas próprias menores, e uma variedade geral se decompõe de forma única em um número finito de componentes irredutíveis. Algebricamente, isso é a decomposição primária do ideal de anulamento, de modo que a geometria e a fatoração de ideais se espelham exatamente sobre um corpo algebricamente fechado.

## Definições e hipóteses

Um espaço topológico não vazio $X$ é irredutível quando $X\neq F_1\cup F_2$ para quaisquer subconjuntos fechados próprios $F_1,F_2\subsetneq X$. Equivalentemente, todo subconjunto aberto não vazio é denso em $X$, e quaisquer dois subconjuntos abertos não vazios se intersectam.

**Definição.** Uma variedade afim é um conjunto algébrico afim irredutível $X\subset\mathbb{A}^n_k$ com a topologia de Zariski induzida. $X$ é irredutível precisamente quando seu anel de coordenadas $k[X]$ é um domínio de integridade. Uma componente irredutível de um conjunto algébrico afim $Y$ é um subconjunto fechado irredutível maximal $Y_i\subset Y$.

## Teorema e demonstração

**Teorema.** Para um conjunto algébrico afim não vazio $X\subset\mathbb{A}^n_k$, as seguintes afirmações são equivalentes: $X$ é irredutível, $I(X)$ é um ideal primo e $k[X]$ é um domínio de integridade. Além disso, $X$ é uma união finita de subconjuntos fechados irredutíveis $X=X_1\cup\dots\cup X_r$, única a menos de reordenação após eliminar repetições, e estes são exatamente suas componentes irredutíveis.

**Esboço da demonstração.** Suponha que $X=F_1\cup F_2$ com subconjuntos fechados próprios e escolha $f_i\in I(F_i)\setminus I(X)$. Então $f_1f_2$ se anula em ambos os $F_i$, logo $f_1f_2\in I(X)$, enquanto nenhum dos $f_i$ pertence a $I(X)$. Portanto $I(X)$ não é primo. Reciprocamente, se $I(X)$ não é primo, tome $fg\in I(X)$ com $f,g\notin I(X)$. Então $X=V(I(X))\subset V(f)\cup V(g)$ e cada interseção com $X$ é própria, logo $X$ é redutível. Para a existência e unicidade das componentes, usa-se a condição de cadeia ascendente no anel noetheriano $k[x_1,\dots,x_n]$, que exclui cadeias descendentes infinitas de conjuntos fechados; os primos minimais de $I(X)$ fornecem as componentes. Essa derivação transforma a decomponibilidade geométrica em multiplicação de funções.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Sobre um corpo algebricamente fechado $k$, considere $X=V(x^2-1)\subset\mathbb{A}^1_k$ com característica diferente de 2. O polinômio se fatora como $(x-1)(x+1)$, logo
$$X=V(x-1)\cup V(x+1)=\{1\}\cup\{-1\}.$$
Cada conjunto unitário é fechado e irredutível, e nenhum contém o outro, então $X$ tem duas componentes irredutíveis e $I(X)=(x^2-1)=(x-1)\cap(x+1)$. O anel de coordenadas $k[x]/(x^2-1)\cong k\times k$ não é um domínio de integridade.

**Contraexemplo.** Conexidade não implica irredutibilidade. Sobre um corpo algebricamente fechado, o conjunto $V(xy)\subset\mathbb{A}^2_k$ é a união dos dois eixos coordenados $V(x)$ e $V(y)$, que se intersectam em $(0,0)$. Assim, $V(xy)$ é conexo, porém redutível, com duas componentes irredutíveis que se encontram em um único ponto.

**Erro comum.** Um estudante pode verificar se um polinômio é irredutível observando apenas seu grau ou se ele tem raiz no corpo base. Sobre um corpo algebricamente fechado, todo polinômio de grau positivo em uma variável se fatora, mas em duas variáveis $y^2-x^3$ não tem fator linear e ainda assim define uma curva irredutível. Deve-se testar a primalidade do ideal, por exemplo provando que o quociente é um domínio de integridade.

## Conceitos relacionados

Esta aula se baseia em anéis de coordenadas e ideais primos. Ela conduz à teoria da dimensão, à decomposição primária, à normalização e aos lugares singulares de curvas e superfícies.
