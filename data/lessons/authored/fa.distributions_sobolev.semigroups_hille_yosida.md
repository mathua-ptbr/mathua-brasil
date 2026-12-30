# Semigrupos fortemente contínuos e Hille-Yosida

Semigrupos de um parâmetro fortemente contínuos descrevem equações de evolução em espaços de Banach. O teorema de Hille-Yosida caracteriza seus geradores por meio de cotas de crescimento da resolvente, enquanto a cota de crescimento controla a estabilidade exponencial e o decaimento.

## Semigrupos fortemente contínuos e seus geradores

Seja $X$ um espaço de Banach. Um **semigrupo fortemente contínuo** (ou semigrupo $C_0$) é uma família $T(t):X\to X$ para $t\ge0$ de operadores lineares limitados tal que $T(0)=I$, $T(t+s)=T(t)T(s)$ para todos $s,t\ge0$ e $t\mapsto T(t)x$ é contínua de $[0,\infty)$ em $X$ para todo $x\in X$. Seu gerador infinitesimal é $Ax=\lim_{t\to0^+}(T(t)x-x)/t$ no domínio $\operatorname{dom}A$ onde o limite existe na norma. O gerador é fechado e densamente definido.

## Teorema

O **teorema de Hille-Yosida** afirma que um operador fechado e densamente definido $A$ gera um semigrupo $C_0$ com $\|T(t)\|<=Me^{\omega t}$ se, e somente se, para todo $\lambda>\omega$ a resolvente existe e $\|R(\lambda,A)^n\|<=M/(\lambda-\omega)^n$ para todos os inteiros $n\ge1$. O quantificador sobre todas as potências $n$ é essencial. Para $M=10$ e $\lambda-\omega=d=19$ a primeira cota da resolvente é $10/19=0,5263\ldots$, que arredonda para 0,53.

### Esboço da demonstração

**Esboço da demonstração:** a necessidade vem da identidade da transformada de Laplace $R(\lambda,A)x=\int_0^\infty e^{-\lambda t}T(t)x\,dt$ e da diferenciação $n-1$ vezes; a suficiência usa as aproximações de Yosida $A_n=n^2R(n,A)-nI$ para construir $T(t)$ como limite forte de semigrupos inteiros.

## Cotas de crescimento para semigrupos diagonais de dimensão finita

Para um semigrupo de dimensão finita $T(t)=e^{tA}$ gerado por uma matriz diagonal $A=\operatorname{diag}(a,b)$ com autovalores reais, a norma é $\|T(t)\|=\max(e^{at},e^{bt})$. A cota de crescimento exponencial é $\omega_0=\inf\{\omega:\exists M\ \|T(t)\|<=Me^{\omega t}\ \forall t\ge0\}=\max(a,b)$.

## Exemplo resolvido

Com $a=-3$ e $b=2$ a cota de crescimento é 2; se ambos os autovalores são negativos, por exemplo $a=-5$ e $b=-9$, a cota de crescimento é $-5$ e o semigrupo decai exponencialmente. Em dimensão infinita a cota de crescimento não precisa ser igual à cota espectral $s(A)=\sup\{\operatorname{Re}\lambda:\lambda\in\sigma(A)\}$ a menos que o semigrupo tenha regularidade adicional, como continuidade eventual na norma ou analiticidade. A cota de Hille-Yosida com $\omega=\omega_0$ dá $\|(\lambda I-A)^{-1}\|\u003c=M/(\lambda-\omega_0)$ para $\lambda>\omega_0$, e para um semigrupo de contração $M=1$ e $\omega_0=0$ isso se torna $\|R(\lambda,A)\|<=1/\lambda$.

## Semigrupos de contração e taxas de decaimento exponencial

Um semigrupo de contração satisfaz $\|T(t)\|<=1$ para todo $t\ge0$; pelo teorema de Hille-Yosida um operador fechado e densamente definido gera tal semigrupo se, e somente se, é dissipativo, ou seja, $\operatorname{Re}\langle Ax,x\rangle\le0$ em um espaço de Hilbert real ou complexo, com condição adequada de imagem para dissipatividade maximal. Se o gerador tem autovalores $-a$ e $-b$ com $a,b>0$, o semigrupo tem autovalores $e^{-at}$ e $e^{-bt}$ e sua taxa de decaimento é $\min(a,b)$: com $a=7$ e $b=12$ a taxa de decaimento é 7 e $\|T(t)\|<=e^{-7t}$. A lei do semigrupo $T(t+s)=T(t)T(s)$ implica que as potências do semigrupo multiplicam os autovalores, de modo que o modo de decaimento mais lento domina o comportamento em tempos longos. A estabilidade exponencial é equivalente a uma cota de crescimento negativa; a compacidade ou a dimensão finita fazem a cota espectral e a cota de crescimento coincidirem e reduzem o teste de estabilidade ao espectro do gerador.

## Contraexemplo

Seja $X=L^2(0,\infty)$ e defina o semigrupo de translação $(T(t)f)(x)=f(x+t)$ para $t\ge0$. Então $T(t)$ é uma isometria em $X$, logo $\|T(t)\|=1$, e $T(0)=I$ com $T(t+s)=T(t)T(s)$. Para cada $f\in L^2(0,\infty)$ fixado, a continuidade da translação dá $\|T(t)f-f\|_2\to0$ quando $t\to0$, então o semigrupo é fortemente contínuo. Seu gerador é o operador fechado e ilimitado $A=-d/dx$ no domínio de Sobolev $\{f\in H^1(0,\infty):f(0)=0\}$; o semigrupo não é contínuo na norma porque $\|T(t)-I\|$ não tende a zero, e o gerador não é limitado. Isso mostra que a continuidade na norma usada para grupos na teoria elementar de EDOs falha no contexto $C_0$.

### Erro comum

Supor que Hille-Yosida precisa apenas da primeira estimativa da resolvente $n=1$, ou esquecer a continuidade forte em $t=0$ ou o domínio fechado e denso do gerador. Também confundir a cota de crescimento com a cota espectral em dimensão infinita; a igualdade exige hipóteses adicionais de regularidade.

## Conceitos relacionados

Esta aula se apoia em Operadores ilimitados, cotas da resolvente e espaços de Sobolev em domínios. Ela prepara equações de evolução parabólicas e hiperbólicas, semigrupos analíticos e a teoria espectral de sistemas dinâmicos.
