# Álgebras C-star

Uma álgebra C-star é uma álgebra de Banach complexa com uma involução que satisfaz $\|a^*a\|=\|a\|^2$. Essa identidade liga a involução algébrica à norma, força a involução a ser isométrica e fornece a teoria espectral e de positividade usada em álgebras de operadores.

## Álgebras C-star e a identidade da involução

Uma **álgebra C-star** é uma álgebra de Banach complexa $\mathbb{A}$ com um mapa $*:\mathbb{A}\to\mathbb{A}$ tal que $(a+b)^* = a^*+b^*$, $(\lambda a)^*=\overline{\lambda}a^*$, $(ab)^*=b^*a^*$, $a^{**}=a$ e a identidade C-star $\|a^*a\|=\|a\|^2$ vale para todo $a\in\mathbb{A}$. A involução é conjugado-linear e um anti-automorfismo.

## Teorema

A involução é isométrica: $\|a^*\|=\|a\|$ para todo $a\in\mathbb{A}$.

### Esboço da demonstração

Da identidade C-star e da submultiplicatividade, $\|a\|^2=\|a^*a\|\le\|a^*\|\|a\|$, logo $\|a\|\le\|a^*\|$ para $a\ne0$. Substituindo $a$ por $a^*$ obtém-se a desigualdade inversa, portanto $\|a^*\|=\|a\|$ para todo $a$.

Uma álgebra C-star com unidade tem identidade 1 com $1^*=1$ e $\|1\|=1$, a menos que seja a álgebra nula. A identidade C-star é estritamente mais forte que a submultiplicatividade: ela controla a involução.

## Exemplo resolvido

Para qualquer elemento de norma $\|a\|=r=17$, a identidade fornece $\|a^*a\|=17^2=289$ sem qualquer hipótese adicional sobre $a$.

## Normas do supremo em exemplos comutativos e álgebras de matrizes

Para um espaço de Hausdorff compacto $X$, a álgebra $C(X)$ das funções contínuas a valores complexos com a norma do supremo e a conjugação ponto a ponto $f^*(x)=\overline{f(x)}$ é uma álgebra C-star comutativa com unidade. De fato, $\|f^*f\|_\infty=\sup_x|\overline{f(x)}f(x)|=(\sup_x|f(x)|)^2=\|f\|_\infty^2$. Para um conjunto finito de $n$ pontos, essa álgebra tem dimensão complexa $n$. Para cada $n\ge1$, a álgebra $M_n(\mathbb{C})$ com a norma de operador e a involução de transposta conjugada $A^*=\overline{A}^{\,T}$ é uma álgebra C-star com unidade de dimensão complexa $n^2$; para $n=38$ a dimensão é $38^2=1444$. Um exemplo escalar menos trivial é a norma de $f(t)=at-bt^2$ em $[0,1]$ na álgebra $C([0,1])$. Se $a>0$, $b>0$ e $a<2b$, o vértice $t=a/(2b)$ está em $(0,1)$, e o valor máximo é $a^2/(4b)$. Com $a=2$ e $b=9$, a norma do supremo é $4/36=0,111\ldots$, que arredonda para 0,11.

## Elementos positivos e espectro

Em uma álgebra C-star com unidade, um elemento $a$ é **autoadjunto** quando $a^*=a$, e é **positivo** quando $a=b^*b$ para algum $b$ ou, equivalentemente, quando $a$ é autoadjunto e $\sigma(a)\subseteq[0,\infty)$. O teorema espectral ou a teoria de Gelfand-Naimark mostra que elementos autoadjuntos têm espectro real, elementos positivos têm espectro não negativo e elementos unitários ($u^*u=uu^*=1$) têm espectro contido na circunferência unitária $\{|\lambda|=1\}$. Além disso, um elemento normal satisfaz $\|a\|=\rho(a)$, e para um elemento autoadjunto $\|a\|=\sup_{\lambda\in\sigma(a)}|\lambda|$. A identidade C-star também implica que a involução é isométrica e que o raio espectral de $a^*a$ é igual a $\|a\|^2$. Para um elemento autoadjunto com autovalores $a$ e $b$, a norma é $\max(|a|,|b|)$, o que pode ser verificado diretamente em uma álgebra de matrizes diagonal. Essas propriedades são usadas para definir estados, representações e a construção GNS.

## Contraexemplo

Seja $\mathbb{A}=C^1([0,1])$ com a norma $\|f\|=\|f\|_\infty+\|f'\|_\infty$ e involução $f^*(t)=\overline{f(t)}$. Esta é uma *-álgebra de Banach comutativa com unidade, mas não é uma álgebra C-star. Seja $f(t)=e^{2\pi i t}$. Então $f^*(t)f(t)=1$, logo $\|f^*f\|=1$, enquanto $\|f\|_\infty=1$ e $\|f'\|_\infty=2\pi$, o que dá $\|f\|=1+2\pi>1$. Portanto $\|f^*f\|=1\ne(1+2\pi)^2=\|f\|^2$ e a identidade C-star falha.

### Erro comum

Supor que toda álgebra de Banach com uma involução é uma álgebra C-star, ou que $\|a^*\|=\|a\|$ e $\|a^*a\|=\|a\|^2$ são automáticos apenas a partir dos axiomas da involução. A identidade C-star é um axioma extra de norma; sem ela, a positividade e a caracterização espectral dos elementos autoadjuntos podem falhar.

## Conceitos relacionados

Esta aula se apoia em álgebras de Banach, espectro de um elemento e conjugação complexa. Ela prepara o teorema de Gelfand-Naimark, a teoria espectral para operadores normais e o teorema de Stone.
