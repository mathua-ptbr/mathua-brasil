# Espaços de Sobolev em domínios

Os espaços de Sobolev $W^{k,p}(\Omega)$ consistem em funções de $L^p$ cujas derivadas fracas até a ordem $k$ também pertencem a $L^p$. São espaços de Banach, generalizam tanto as funções suaves quanto as funções de energia finita e fornecem o ambiente natural para soluções fracas de equações diferenciais parciais.

## Definição e a norma de Sobolev

Seja $\Omega\subseteq\mathbb{R}^n$ aberto, seja $1\le p\le\infty$ e seja $k\ge0$ um inteiro. O espaço de Sobolev $W^{k,p}(\Omega)$ consiste em funções $u\in L^p(\Omega)$ tais que, para todo multi-índice $\alpha$ com $|\alpha|\le k$, existe uma derivada fraca $D^\alpha u\in L^p(\Omega)$ satisfazendo $\int_\Omega u\,D^\alpha\varphi=(-1)^{|\alpha|}\int_\Omega D^\alpha u\,\varphi$ para toda $\varphi\in C_c^\infty(\Omega)$. A norma é $\|u\|_{W^{k,p}}=\big(\sum_{|\alpha|\le k}\|D^\alpha u\|_p^p\big)^{1/p}$ para $p$ finito, com a modificação usual por supremo para $p=\infty$. O espaço é completo, logo um espaço de Banach, porque uma sequência de Cauchy na norma é de Cauchy em $L^p$ juntamente com todas as suas derivadas fracas e os limites satisfazem as identidades de integração por partes. Para $k=1$ e $p=2$ em $(0,1)$, a norma $H^1$ ao quadrado de $u(x)=ax+b$ é $\|u\|_2^2+\|u'\|_2^2=a^2/3+ab+b^2+a^2$. Multiplicando por 3 obtém-se $4a^2+3ab+3b^2$; com $a=-4$ e $b=6$ isso é $64-72+108=100$.

## Derivadas fracas e integração por partes

A derivada fraca é única quase em toda parte e coincide com a derivada clássica quando $u$ é suficientemente suave.

## Teorema

Se $u(x)=c|x|$ em $(-a,a)$, então $u'=c\operatorname{sgn}(x)$ fracamente, e para a integral de teste $\int_{-a}^a u'(x)x\,dx=c\int_{-a}^a|x|\,dx=c a^2$. Com $c=15$ e $a=7$ isso é $15\cdot49=735$.

### Esboço da demonstração

**Demonstração da derivada fraca:** para uma função de teste $\varphi\in C_c^\infty(-a,a)$, separando em zero e integrando por partes obtém-se $\int_0^a c x\varphi'(x)\,dx=-c\int_0^a\varphi(x)\,dx$ e $\int_{-a}^0 c(-x)\varphi'(x)\,dx=c\int_{-a}^0\varphi(x)\,dx$. Somando, obtém-se $-\int_{-a}^a c\operatorname{sgn}(x)\varphi(x)\,dx$, que é a identidade da derivada fraca. Funções em $W^{1,p}$ em um intervalo são absolutamente contínuas após modificação em um conjunto de medida nula, portanto não podem ter descontinuidades de salto; em dimensões maiores, funções em $W^{1,p}$ não precisam ser contínuas quando $p\le n$.

## Contagens de multi-índices e estrutura da norma de Sobolev

A norma de Sobolev de ordem $k$ contém um termo para cada multi-índice $\alpha=(\alpha_1,\dots,\alpha_n)$ com $|\alpha|\le k$. O número de tais multi-índices é a contagem de estrelas e barras $\binom{n+k}{k}$: escrevendo $|\alpha|+\alpha_{n+1}=k$ com uma variável de folga não negativa $\alpha_{n+1}$ obtém-se $\binom{n+k}{k}$ soluções.

## Exemplo resolvido

Para $n=6$ e $k=8$ isso é $\binom{14}{8}=3003$. No caso hilbertiano $H^k(\Omega)=W^{k,2}(\Omega)$ a norma provém do produto interno $\langle u,v\rangle_{H^k}=\sum_{|\alpha|\le k}\int_\Omega D^\alpha u\,\overline{D^\alpha v}$, e a transformada de Fourier fornece a representação equivalente por peso $\|u\|_{H^k}^2=\int(1+|\xi|^2)^k|\widehat u(\xi)|^2\,d\xi$ em $\mathbb{R}^n$. A contagem $\binom{n+k}{k}$ cresce polinomialmente em $n$ e $k$ e fornece o número de componentes de jato necessárias para enunciar a norma de Sobolev.

## Contraexemplo

A função sinal $\operatorname{sgn}(x)$ em $(-1,1)$ pertence a $L^p$ para todo $p<\infty$, mas não pertence a $W^{1,p}(-1,1)$. Sua derivada no sentido das distribuições é $2\delta_0$, que não é uma função em $L^p$; equivalentemente, integrar por partes através do salto produz um termo de fronteira que não pode ser representado por uma função de $L^p$. Assim, pertencer a $L^p$ não implica diferenciabilidade fraca com derivada fraca em $L^p$, e as derivadas fracas não podem ser definidas meramente como derivadas clássicas quase em toda parte.

### Erro comum

Pensar que toda função de $L^p$ tem derivada fraca, ou supor que uma função com descontinuidade de salto pertence a $W^{1,p}$. Também esquecer de verificar todas as derivadas até a ordem $k$; uma função pode ter uma derivada fraca em $L^p$ e não ter todas as derivadas parciais mistas exigidas para um espaço de Sobolev de ordem superior.

## Conceitos relacionados

Esta aula se baseia em Derivadas no sentido das distribuições, Integração de Lebesgue e cálculo com multi-índices. Ela prepara o teorema de imersão de Sobolev, o teorema de Rellich-Kondrachov e o teorema de Lax-Milgram.
