# Cálculo funcional holomorfo

O cálculo funcional holomorfo estende polinômios e séries de potências a funções holomorfas de um elemento de uma álgebra de Banach. Ele constrói $f(a)$ a partir da resolvente por meio de uma integral de Cauchy e respeita o espectro, produtos e somas.

## Cálculo funcional holomorfo via a resolvente

Seja $\mathbb{A}$ uma álgebra de Banach complexa com unidade e seja $a\in\mathbb{A}$ com espectro compacto não vazio $\sigma(a)$. Seja $U\subseteq\mathbb{C}$ um conjunto aberto que contém $\sigma(a)$ e seja $f:U\to\mathbb{C}$ holomorfa. Escolha finitas regiões limitadas com fronteiras suaves orientadas positivamente $\Gamma_1,\dots,\Gamma_m$ contidas em $U\setminus\sigma(a)$ tais que seus interiores cubram $\sigma(a)$.

## Teorema

Defina $f(a)=\frac{1}{2\pi i}\sum_j\int_{\Gamma_j}f(z)(z1-a)^{-1}\,dz$. A integral é uma integral de Riemann de uma função contínua com valores na álgebra de Banach sobre um contorno compacto e converge em norma.

### Esboço da demonstração

**Demonstração da boa definição:** a identidade da resolvente e o teorema de Cauchy mostram que deformar os contornos dentro de $U\setminus\sigma(a)$ não altera a integral. A aplicação $f\mapsto f(a)$ é um homomorfismo de álgebras, coincide com o cálculo polinomial em polinômios e envia a constante 1 em 1. Segue o teorema do mapeamento espectral: $\sigma(f(a))=f(\sigma(a))$.

## Exemplo resolvido

Por exemplo, em um operador diagonal com autovalores $a$ e $b$, a função $f(z)=z^2$ fornece $f(A)$ com autovalores $a^2$ e $b^2$, de modo que $\operatorname{tr}(A^2)=a^2+b^2$. Com $a=-2$ e $b=-4$, o traço é $4+16=20$.

## Blocos de Jordan e derivadas

Se $J=\begin{pmatrix}\lambda&1\\0&\lambda\end{pmatrix}=\lambda I+N$ com $N^2=0$ e $f$ é holomorfa em uma vizinhança de $\lambda$, então $f(J)=f(\lambda)I+f'(\lambda)N$, de modo que a entrada $(1,2)$ de $f(J)$ é $f'(\lambda)$. **Esboço da demonstração:** a série de Taylor de $f$ em $\lambda$ converge uniformemente em um pequeno círculo em torno de $\lambda$ e $N$ é nilpotente. Portanto, $f(\lambda I+N)=\sum_{n\ge0}\frac{f^{(n)}(\lambda)}{n!}N^n=f(\lambda)I+f'(\lambda)N$ porque $N^2=0$. Para $f(z)=z^k$ com $k\ge2$, isso fornece a entrada $(1,2)$ igual a $k\lambda^{k-1}$. Com $\lambda=-3$ e $k=3$, a entrada é $3(-3)^2=27$; com $\lambda=-2$ e $k=5$, é $5(-2)^4=80$. Para um bloco de Jordan de tamanho $m$, conservam-se as derivadas até a ordem $m-1$; truncar na primeira derivada estaria errado para um bloco maior. A holomorfia perto de $\lambda$ é necessária para que as derivadas existam e a série de Taylor convirja em uma vizinhança de $\lambda$.

## Funções racionais e avaliação da resolvente

Uma função racional com denominador não nulo no espectro é o exemplo básico de cálculo funcional holomorfo. Se $f(z)=1/(z-c)$ com $c\notin\sigma(a)$, então $f(a)=(a-c1)^{-1}$, que é o negativo da resolvente em $c$. Para um autovalor escalar ou diagonal $\lambda=a$ com $c=a-d$ e $d\ne0$, o valor é $f(a)=1/d$. Com $\lambda=-12$ e $d=100$, o valor é $1/100=0,01$; mais geralmente, o valor depende apenas da diferença $d=a-c$. Isso está de acordo com a fórmula integral de Cauchy: um contorno que envolve $\lambda$ mas não $c$ fornece resíduo 1 e valor $1/(\lambda-c)$. O mesmo princípio calcula potências inversas: se $a$ é invertível, $f(z)=1/z$ é holomorfa em uma vizinhança de $\sigma(a)$ e $f(a)=a^{-1}$. A fórmula é válida para toda $f$ holomorfa em uma vizinhança do espectro, não apenas para polinômios.

## Contraexemplo

Seja $f(z)=1/z$. No espectro $\sigma(a)=\{0\}$, a função $f$ tem um polo em 0 e não é holomorfa em nenhuma vizinhança aberta do espectro. Tomando $a=0$ ou o nilpotente $J=\begin{pmatrix}0&1\\0&0\end{pmatrix}$, não existe elemento $f(a)$ obtido a partir da integral de Cauchy porque a resolvente $(z1-a)^{-1}$ tem um polo dentro de todo contorno que envolve 0. Isso mostra por que a hipótese de que $f$ é holomorfa em uma vizinhança aberta de $\sigma(a)$ não pode ser enfraquecida para definir $f$ apenas no espectro.

### Erro comum

Aplicar uma função entrada por entrada a um bloco de Jordan não diagonal e esquecer o termo da derivada, ou definir $f(a)$ para uma função que é contínua mas não holomorfa perto do espectro. Em um bloco de Jordan, a entrada fora da diagonal é $f'(\lambda)$, não $f(\lambda)$ nem zero; a continuidade sozinha não fornece um cálculo funcional holomorfo.

## Conceitos relacionados

Esta aula se baseia em Espectro de um elemento, Conjunto resolvente e resolvente e teoria de funções analíticas complexas. Ela prepara o teorema espectral para operadores normais e o teorema de Stone.
