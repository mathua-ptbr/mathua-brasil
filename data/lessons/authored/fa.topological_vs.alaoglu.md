# Teorema de Banach-Alaoglu

O teorema de Banach-Alaoglu afirma que a bola unitária fechada de um espaço dual é compacta na topologia fraca-estrela. Ele converte limitação pontual em compacidade sem qualquer hipótese de separabilidade ou reflexividade e é uma pedra angular dos argumentos de existência variacional.

## Teorema de Banach-Alaoglu e suas hipóteses

Seja $X$ um espaço normado sobre $\mathbb{R}$ ou $\mathbb{C}$ e seja $B_{X^*}=\{f\in X^*:\|f\|\le1\}$.

## Teorema

Então $B_{X^*}$ é compacta na topologia fraca-estrela $\sigma(X^*,X)$. De modo mais geral, a bola $\{f:\|f\|\le M\}$ é fraca-estrela compacta para todo $M\ge0$.

### Esboço da demonstração

**Esboço da demonstração:** associe a cada $f\in B_{X^*}$ a tupla $(f(x))_{x\in X}$ no produto $P=\prod_{x\in X}\{z\in\mathbb{F}:|z|\le\|x\|\}$. Cada fator é um disco ou intervalo fechado compacto, logo $P$ é compacto pelo teorema de Tychonoff. A imagem é fechada porque é definida pelas identidades lineares $f(x+y)=f(x)+f(y)$ e $f(\lambda x)=\lambda f(x)$ e pela limitação da norma. A aplicação é um homeomorfismo sobre sua imagem quando $X^*$ carrega a topologia fraca-estrela, pois a topologia fraca-estrela é precisamente a topologia da avaliação por coordenadas. Portanto $B_{X^*}$ é compacta. Observe que não é necessária a completude de $X$ nem a separabilidade.

## Compacidade fraca-estrela a partir de Tychonoff

A demonstração torna explícita a estrutura de quantificadores da compacidade: para toda cobertura aberta por conjuntos fraca-estrela abertos existe uma subcobertura finita, equivalentemente toda rede em $B_{X^*}$ possui uma sub-rede convergindo fraca-estrela para algum $f\in B_{X^*}$. A compacidade fornece uma **sub-rede**, não uma subsequência; uma subsequência existe apenas sob hipóteses adicionais de metrizabilidade ou separabilidade, como a separabilidade de $X$. A restrição ao caso finito-dimensional é instrutiva: para $X=\mathbb{R}^n$ com a norma $\ell^1$, $X^*=\ell^\infty$ é finito-dimensional e a compacidade fraca-estrela da bola dual é a compacidade usual do cubo $[-M,M]^n$.

## Exemplo resolvido

Para $n=12$ o cubo unitário tem $2^{12}=4096$ pontos extremos, e o cubo de raio $M=6$ tem o mesmo número.

## Cotas duais e pontos extremos de bolas finito-dimensionais

Antes de aplicar a compacidade, a cota dual elementar é útil: se $\|f\|\le M$ e $\|x\|\le R$ então $|f(x)|\le MR$. Com $M=8$ e $R=25$ a cota garantida é 200. Para $x\in\ell^1_n$ com todas as $n$ coordenadas iguais a $a>0$, a norma dual de $\ell^1_n$ é a norma $\ell^\infty_n$, logo $\max_{|f(x)|\le M}|f(x)|=M\|x\|_1=Mna$. Com $n=13$, $a=1$ e $M=12$ o máximo é $12\cdot13=156$. Esse cálculo é a sombra finito-dimensional do pareamento dual $\langle f,x\rangle=f(x)$ e é uma verificação útil para cálculos de norma dual.

## Contraexemplo

A bola unitária fechada de $\ell^2$ não é compacta na topologia da norma: a sequência $e_n$ tem $\|e_n\|=1$ e $\|e_n-e_m\|_2=\sqrt2$ para $n\ne m$, logo não possui subsequência convergente em norma. Banach-Alaoglu não contradiz isso porque fornece compacidade fraca-estrela de uma bola dual, e a topologia fraca de um espaço reflexivo é mais fraca que sua topologia da norma. Afirmar que Alaoglu fornece compacidade em norma da bola é falso em todo espaço de Banach de dimensão infinita.

### Erro comum

Acreditar que a compacidade produz uma sequência convergente em vez de uma sub-rede convergente, ou aplicar Banach-Alaoglu à bola unitária de $X$ em vez da bola unitária de $X^*$. O teorema trata da topologia fraca-estrela em um espaço dual e especificamente de suas bolas fechadas.

## Conceitos relacionados

Esta aula se apoia em Topologia fraca-estrela e compacidade de Tychonoff. Ela prepara Krein-Milman, espaços reflexivos e resultados de existência em análise variacional.
