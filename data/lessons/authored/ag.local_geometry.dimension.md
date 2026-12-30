# Dimensão de variedades

A dimensão é um invariante local e global que mede o número de parâmetros independentes em uma variedade. Algebricamente, é a dimensão de Krull do anel de coordenadas, equivalentemente o grau de transcendência do corpo de funções, literalmente o comprimento máximo de uma cadeia de ideais primos. Para uma variedade definida por equações independentes, a dimensão esperada é a dimensão do espaço ambiente menos a codimensão, mas equações não independentes podem deixar componentes maiores.

## Definições e hipóteses

Seja $X$ um conjunto algébrico afim não vazio sobre um corpo $k$. A dimensão de Krull de um anel $R$ é o supremo dos comprimentos $d$ de cadeias de ideais primos $\mathfrak{p}_0\subsetneq\mathfrak{p}_1\subsetneq\dots\subsetneq\mathfrak{p}_d$. A dimensão de $X$ é
$$\dim X=\dim k[X],$$
e para uma variedade irredutível sobre $k$ isso é igual a $\operatorname{trdeg}_k k(X)$.

**Definição.** A codimensão de um subconjunto fechado irredutível $Y\subset X$ é $\operatorname{codim}(Y,X)=\dim X-\dim Y$. Para um ponto fechado $P\in X$, a dimensão local $\dim\mathcal{O}_{X,P}$ é a dimensão de Krull do anel local em $P$, e para uma variedade de tipo finito sobre um corpo essa dimensão local é igual a $\dim X$ em todo ponto fechado.

## Teorema e demonstração

**Teorema.** Seja $X\subset\mathbb{A}^n_k$ um conjunto algébrico afim com componentes irredutíveis $X_1,\dots,X_r$. Então $\dim X=\max_i\dim X_i$. Se $X$ é definido por $r$ equações $f_1,\dots,f_r$ que formam uma sequência regular, então toda componente irredutível de $X$ tem dimensão $n-r$. Em particular, toda hipersuperfície $V(f)$ tem todas as componentes de dimensão $n-1$, enquanto a união de dois planos e uma reta em $\mathbb{A}^3$ tem dimensão dois, em vez de um valor esperado menor.

**Esboço da demonstração.** Os ideais primos minimais de $k[X]$ correspondem às componentes irredutíveis, e uma cadeia de primos pode ser refinada até uma cadeia maximal terminando em um primo minimal; o comprimento máximo é atingido em algum primo minimal, o que fornece a fórmula do máximo. Para o enunciado de interseção completa, o teorema do ideal principal mostra que cada quociente sucessivo por um divisor de zero não nulo $f_i$ diminui a dimensão de Krull em exatamente uma unidade quando $f_i$ evita os primos minimais do quociente anterior. Logo $\dim k[x_1,\dots,x_n]/(f_1,\dots,f_r)=n-r$. Essa dedução mostra que a fórmula ingênua de contagem de equações exige a hipótese de sequência regular.

A normalização de Noether fornece uma demonstração alternativa da fórmula da dimensão para variedades afins sobre um corpo: existe um morfismo finito e sobrejetor $X\to\mathbb{A}^d_k$, onde $d=\dim X$, e morfismos finitos preservam a dimensão.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Considere $X=V(xy,xz)\subset\mathbb{A}^3_k$. A equação $x(y,z)=(0,0)$ fornece duas componentes irredutíveis: o plano $V(x)$ de dimensão dois e a reta $V(y,z)$ de dimensão um. Portanto, $\dim X=\max(2,1)=2$. As duas equações que definem o conjunto não formam uma sequência regular porque $x$ divide ambas, e subtrair dois de três daria o valor incorreto um.

**Contraexemplo.** Duas equações em $\mathbb{A}^3$ não precisam definir uma variedade unidimensional. Para $X=V(xy,xz)$ acima, a dimensão é dois, maior que $3-2=1$, precisamente porque as equações compartilham o fator $x$. Assim, a codimensão pode ser estritamente menor que o número de geradores. De modo semelhante, o conjunto vazio tem dimensão menos infinito e exige convenções separadas nas fórmulas de dimensão.

**Erro comum.** Um estudante pode somar ou tirar a média das dimensões das componentes, ou supor que toda variedade definida por $r$ equações tem dimensão $n-r$. A dimensão de uma união é o máximo sobre suas componentes, não uma soma: a união de dois eixos no plano tem dimensão um, não zero, e a união do plano e da reta acima tem dimensão dois. Sempre decomponha em componentes irredutíveis ou verifique uma sequência regular antes de aplicar $n-r$.

## Conceitos relacionados

Esta aula se apoia em corpos de funções e variedades irredutíveis. Ela fundamenta espaços tangentes, suavidade, multiplicidade de interseção e o teorema da dimensão para variedades projetivas.
