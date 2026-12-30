# Teorema espectral para operadores normais

O teorema espectral para operadores normais substitui a medida espectral na reta real de um operador autoadjunto por uma medida com valores em projeções no plano complexo. A normalidade fornece projeções espectrais ortogonais, um cálculo funcional para funções contínuas sobre o espectro e uma fórmula do traço de Hilbert-Schmidt em dimensão finita.

## Teorema espectral para operadores normais

Seja $H$ um espaço de Hilbert complexo e seja $T\in B(H)$ normal, de modo que $TT^*=T^*T$.

## Teorema

Existe uma única medida com valores em projeções $E$ sobre os subconjuntos de Borel de $\mathbb{C}$ com suporte no espectro compacto $\sigma(T)$ tal que $T=\int_{\mathbb{C}}\lambda\,dE(\lambda)$. O teorema espectral é equivalente à existência de uma equivalência unitária entre $T$ e a multiplicação por uma função de Borel limitada sobre uma soma direta de espaços de medida. Para toda função contínua $f:\sigma(T)\to\mathbb{C}$ o cálculo funcional satisfaz $\|f(T)\|=\sup_{\lambda\in\sigma(T)}|f(\lambda)|$ e $\sigma(f(T))=f(\sigma(T))$. A norma do operador é o maior módulo espectral: $\|T\|=\sup_{\lambda\in\sigma(T)}|\lambda|$. Para um operador normal diagonal com autovalores $a=-8$, $b=14$ e $c=-5$ a norma é $\max(8,14,5)=14$.

### Esboço da demonstração

**Esboço da demonstração:** escreva $T=A+iB$ com $A=(T+T^*)/2$ e $B=(T-T^*)/(2i)$ autoadjuntos e que comutam; operadores autoadjuntos que comutam têm uma medida espectral conjunta no plano, e a aproximação polinomial sobre $\sigma(T)$ se estende a funções contínuas.

## Normas do cálculo polinomial e funcional

Para um operador normal a identidade $\|f(T)\|=\sup_{\lambda\in\sigma(T)}|f(\lambda)|$ transforma todo cálculo de norma em um supremo sobre o espectro. Em particular $\|T^k\|=\|T\|^k$ e $\|p(T)\|=\sup_{\lambda\in\sigma(T)}|p(\lambda)|$ para todo polinômio $p$.

## Exemplo resolvido

Para um exemplo com autovalores reais $a=5$ e $b=3$ e $p(z)=d z^2+c$ com $d=5$ e $c=9$, os valores são $p(5)=5\cdot25+9=134$ e $p(3)=5\cdot9+9=54$, de modo que a norma é 134. Sobre $\mathbb{C}$ a mesma fórmula usa o módulo $|p(\lambda)|$ nos pontos espectrais complexos. A normalidade é necessária para esse cálculo funcional isométrico: um bloco de Jordan não normal pode ter uma entrada fora da diagonal grande que é invisível aos autovalores. Para funções de Borel limitadas o cálculo funcional se estende das funções contínuas por limites na topologia de operadores forte.

## Normas de Frobenius e diagonalização espectral

Em dimensão finita um operador normal é unitariamente diagonalizável: existe uma base ortonormal de autovetores e $T=U\Lambda U^*$ com $U$ unitária e $\Lambda$ diagonal. A conjugação unitária preserva a norma de Frobenius (Hilbert-Schmidt), de modo que $\|T\|_{HS}^2=\sum_i|\lambda_i|^2$, e preserva o traço, de modo que $\operatorname{tr}(T)=\sum_i\lambda_i$. Para um operador normal com autovalores $a=7$, $b=-12$ e $c=-7$ a soma dos módulos ao quadrado é $49+144+49=242$. Autoespaços distintos são ortogonais, e a projeção espectral sobre um autovalor é a projeção ortogonal sobre seu autoespaço. Esse quadro em dimensão finita é o modelo para o teorema espectral geral, no qual integrais substituem somas finitas e projeções espectrais ortogonais substituem projeções coordenadas.

## Contraexemplo

Seja $T=[[1,1],[0,1]]$ sobre $\mathbb{C}^2$. Seu único autovalor é 1, de modo que seu espectro é $\{1\}$ e o raio espectral é 1. No entanto $T^*T=[[1,1],[1,2]]$ e $TT^*=[[2,1],[1,1]]$ diferem, logo $T$ não é normal, e $\|T\|=1$ mas $T^2=[[1,2],[0,1]]$ tem norma maior que 1. Assim, a fórmula da norma espectral normal $\|T^k\|=\|T\|^k$ falha para uma matriz não normal mesmo que todos os autovalores sejam reais.

### Erro comum

Pensar que toda matriz com autovalores reais é normal, ou que o teorema espectral para operadores normais se aplica a todos os operadores limitados. Também esquecer que um operador normal pode ter autovalores complexos em qualquer lugar de um subconjunto compacto do plano complexo, e não apenas sobre a reta real ou a circunferência unitária.

## Conceitos relacionados

Esta aula se baseia em Operadores normais, Teorema espectral para operadores autoadjuntos limitados e cálculo funcional. Ela prepara Operadores unitários, Teorema de Stone e a teoria espectral tanto de operadores normais quanto não normais.
