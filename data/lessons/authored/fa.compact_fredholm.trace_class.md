# Operadores de classe traço

Operadores de classe traço são os operadores com valores singulares somáveis. Eles formam um ideal de Schatten, carregam um traço absolutamente convergente e independente da base e são o dual dos operadores compactos em um espaço de Hilbert.

## Operadores de classe traço e norma traço

Seja $H$ um espaço de Hilbert separável e seja $T\in B(H)$ com valores singulares $s_n(T)$. Então $T$ é **de classe traço** quando $\|T\|_1=\sum_{n=1}^{\infty}s_n(T)<\infty$. A quantidade $\|T\|_1$ é a norma traço. Todo operador de classe traço é compacto e é o produto de dois operadores de Hilbert-Schmidt; reciprocamente, um produto de dois operadores de Hilbert-Schmidt é de classe traço. Se $(e_n)$ é uma base ortonormal qualquer, então $\operatorname{tr}(T)=\sum_n\langle Te_n,e_n\rangle$ converge absolutamente e é independente da base, com $|\operatorname{tr}(T)|\le\|T\|_1$. Para um operador de classe traço diagonal com autovalores $a=3$, $b=5$ e $c=7$, o traço é $3+5+7=15$. O traço é linear, cíclico quando os produtos são de classe traço e satisfaz $\operatorname{tr}(T^*)=\overline{\operatorname{tr}(T)}$. O dual dos operadores compactos $K(H)$ é isometricamente isomorfo aos operadores de classe traço por meio de $S\mapsto\operatorname{tr}(ST)$.

## Norma traço geométrica e o ideal de Schatten

Um operador diagonal de classe traço com valores singulares $a,a/k,a/k^2,\ldots$ tem norma traço dada pela série geométrica $a\sum_{n=0}^{\infty}k^{-n}=a/(1-1/k)=ak/(k-1)$ para $a>0$ e $k>1$ inteiro. Com $a=36$ e $k=4$, isso é $36\cdot4/3=48$.

## Teorema

A norma traço é uma norma de ideal: se $S$ é limitado e $T$ é de classe traço, então $\|ST\|_1\le\|S\|\|T\|_1$ e $\|TS\|_1\le\|T\|_1\|S\|$.

### Esboço da prova

**Esboço da prova:** use a caracterização dual $\|T\|_1=\sup\{|\operatorname{tr}(AT)|:\|A\|\le1\}$; então $|\operatorname{tr}(AST)|\le\|SA\|\|T\|_1\le\|S\|\|T\|_1$. A norma traço é completa e satisfaz a desigualdade triangular, de modo que os operadores de classe traço formam um espaço de Banach no qual os operadores de posto finito são densos.

## Traços de posto um e verificações em dimensão finita

Para $u,v\in H$, o operador de posto um $T(x)=\langle x,u\rangle v$ tem um único valor singular não nulo $\|u\|\|v\|$, logo é de classe traço com traço $\operatorname{tr}(T)=\langle v,u\rangle$.

## Exemplo resolvido

Para $u=(3,-2)$ e $v=(4,5)$, o traço é $3\cdot4+(-2)\cdot5=12-10=2$. Em dimensão finita, o traço de uma matriz é a soma de suas entradas diagonais e é igual à soma de seus autovalores contados com multiplicidade algébrica. Para um operador de classe traço autoadjunto, a norma traço é igual a $\sum|\lambda_n|$, enquanto para um operador de classe traço geral ela é igual à soma dos valores singulares, que são os autovalores de $|T|=\sqrt{T^*T}$. O traço de um comutador $[A,B]=AB-BA$ é zero sempre que $AB$ e $BA$ são de classe traço, porque a ciclicidade fornece traços iguais.

## Contraexemplo

O operador diagonal $T=\operatorname{diag}(1/n)$ em $\ell^2$ é de Hilbert-Schmidt porque $\sum_n1/n^2=\pi^2/6<\infty$. Sua norma traço é $\sum_n1/n=\infty$, logo não é de classe traço. Assim, a inclusão $S_1(H)\subseteq S_2(H)$ é estrita em dimensão infinita; a somabilidade dos quadrados é mais fraca do que a somabilidade dos próprios valores singulares. O traço de $T$ não é dado por uma série absolutamente convergente em nenhuma base ortonormal, de modo que a fórmula do traço independente da base não pode ser aplicada a ele.

### Erro comum

Supor que todo operador de Hilbert-Schmidt é de classe traço, ou que todo operador compacto tem traço finito. A hierarquia em dimensão infinita é $S_1\subseteq S_2\subseteq K$, com inclusões estritas. Além disso, não aplique a propriedade cíclica do traço a produtos que não são de classe traço sem justificativa.

## Conceitos relacionados

Esta aula se apoia em operadores de Hilbert-Schmidt e ideais de Schatten. Ela prepara as classes de Schatten, a fórmula do traço para operadores integrais e os determinantes de Fredholm.
