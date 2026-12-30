# Teorema de Gelfand-Naimark

O teorema de Gelfand-Naimark comutativo identifica toda C*-álgebra comutativa com unidade com $C(X)$ para um espaço de Hausdorff compacto $X$ de caracteres. A teoria não comutativa representa uma C*-álgebra geral fielmente em um espaço de Hilbert, de modo que ambas as formas convertem álgebra abstrata em álgebras concretas de funções ou de operadores.

## Teorema de Gelfand-Naimark comutativo

Seja $\mathbb{A}$ uma C*-álgebra complexa comutativa com unidade. Seja $\Delta(\mathbb{A})$ o conjunto dos homomorfismos de álgebra complexa não nulos (caracteres) com a topologia fraca-estrela proveniente do pareamento dual entre $\mathbb{A}$ e $\mathbb{A}^*$.

## Teorema

Então $\Delta(\mathbb{A})$ é um espaço de Hausdorff compacto e a transformada de Gelfand $\Gamma:\mathbb{A}\to C(\Delta(\mathbb{A}))$, $\Gamma(a)(\varphi)=\varphi(a)$, é um $*$-isomorfismo isométrico sobre $C(\Delta(\mathbb{A}))$. A involução é respeitada: $\Gamma(a^*)(\varphi)=\varphi(a^*)=\overline{\varphi(a)}=\overline{\Gamma(a)(\varphi)}$.

### Esboço da demonstração

**Esboço da demonstração:** os caracteres são contínuos de norma 1 e o espaço de caracteres é fraca-estrela compacto por Alaoglu e pela fechadura das relações multiplicativas. A transformada de Gelfand é um homomorfismo de álgebra com $\|\Gamma(a)\|_\infty\le\|a\|$. A identidade C*-estrela eleva isso à igualdade: $\|\Gamma(a)\|_\infty^2=\|\Gamma(a^*a)\|_\infty\le\|a^*a\|=\|a\|^2$ etc., usando que a norma da transformada de Gelfand é igual ao raio espectral e que $a^*a$ é normal. A sobrejetividade sobre $C(\Delta(\mathbb{A}))$ segue do teorema de Stone-Weierstrass aplicado à subálgebra autoadjunta fechada $\Gamma(\mathbb{A})$, que separa pontos e contém as constantes. A versão sem unidade identifica $\mathbb{A}$ com $C_0(X)$.

## Norma a partir dos valores dos caracteres e raio espectral

Para uma C*-álgebra comutativa com unidade, a norma da transformada de Gelfand é igual à norma de operador: $\|a\|=\sup_{\varphi\in\Delta(\mathbb{A})}|\varphi(a)|=\rho(a)$ para todo $a\in\mathbb{A}$. A primeira igualdade é a parte isométrica de Gelfand-Naimark; a segunda é a identificação padrão da norma de Gelfand com o raio espectral. Como $a$ é normal em uma álgebra comutativa, isso é consistente com o fato geral de C*-álgebras de que $\|a\|=\rho(a)$ para elementos normais.

## Exemplo resolvido

Por exemplo, em $\mathbb{A}=\mathbb{C}^3\cong C(\{1,2,3\})$, um elemento com valores de coordenadas $8,14,-8$ tem norma $\max(8,14,8)=14$. Em $C(X)$ a norma é simplesmente a norma do supremo da função. A igualdade é um fortalecimento estrito da desigualdade contrativa $\|\Gamma(a)\|_\infty\le\|a\|$, válida em uma álgebra de Banach comutativa geral; a força extra vem da identidade C*-estrela e do fato de que a involução torna a imagem fechada sob conjugação complexa.

## Ideais maximais e quocientes de dimensão finita

Em $C(X)$ com $X$ de Hausdorff compacto, os caracteres são exatamente as avaliações pontuais $f\mapsto f(x)$ com $x\in X$. Para cada $x$, o núcleo da avaliação $M_x=\{f\in C(X):f(x)=0\}$ é um ideal maximal, o quociente $C(X)/M_x$ é isomorfo a $\mathbb{C}$ via avaliação e $M_x$ tem codimensão 1. Se $X$ tem $n$ pontos, então $C(X)\cong\mathbb{C}^n$ tem dimensão $n$ e $M_x$ tem dimensão $n-1$; para $n=59$ o ideal maximal tem dimensão 58. Esses ideais são os ideais maximais fechados de $C(X)$, e todo ideal fechado próprio está contido em algum $M_x$ pela bijeção de caracteres do teorema de Gelfand-Mazur. No contexto não comutativo, a construção de Gelfand-Naimark-Segal representa $\mathbb{A}$ fielmente em um espaço de Hilbert, e o teorema de Gelfand-Naimark para C*-álgebras gerais afirma que toda C*-álgebra é isometricamente $*$-isomorfa a uma $*$-subálgebra fechada na norma de operadores limitados em um espaço de Hilbert.

## Contraexemplo

A álgebra $M_2(\mathbb{C})$ é uma C*-álgebra com unidade, mas não pode ser isomorfa a $C(X)$ para nenhum espaço de Hausdorff compacto $X$, porque $C(X)$ é comutativa enquanto $M_2(\mathbb{C})$ não é: as matrizes $E_{12}$ e $E_{21}$ satisfazem $E_{12}E_{21}\ne E_{21}E_{12}$. Assim, o teorema de Gelfand-Naimark comutativo precisa da hipótese de que $\mathbb{A}$ é comutativa; C*-álgebras não comutativas exigem, em vez disso, a teoria de representação em espaços de Hilbert.

### Erro comum

Aplicar a identificação de Gelfand-Naimark comutativa a uma C*-álgebra não comutativa, ou tratar a transformada de Gelfand como um $*$-isomorfismo quando a involução é ignorada. Além disso, no caso sem unidade o alvo é $C_0(X)$ em vez de $C(X)$ com uma identidade.

## Conceitos relacionados

Esta lição baseia-se em C*-álgebras, Caracteres e ideais maximais e Transformada de Gelfand. Ela prepara os teoremas espectrais para operadores normais, o teorema de Stone e as álgebras de von Neumann.
