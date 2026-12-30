# Distribuições

Uma distribuição em um subconjunto aberto do espaço euclidiano é um funcional linear contínuo sobre as funções teste. As distribuições estendem funções, incluem a delta de Dirac e suas derivadas, sustentam a diferenciação de ordem arbitrária e carregam uma noção bem definida de ordem e suporte.

## Definição e distribuições regulares

Seja $\Omega\subseteq\mathbb{R}^n$ aberto. Uma **distribuição** em $\Omega$ é uma aplicação linear $T:C_c^\infty(\Omega)\to\mathbb{C}$ que é contínua no seguinte sentido: para todo compacto $K\subset\Omega$ existem uma constante $C_K\ge0$ e um inteiro $k_K\ge0$ tais que $|T(\varphi)|\le C_K\sum_{|\alpha|\le k_K}\sup_K|\partial^\alpha\varphi|$ para toda $\varphi\in C_c^\infty(\Omega)$ com suporte em $K$. Toda função localmente integrável $f\in L^1_{\mathrm{loc}}(\Omega)$ define uma distribuição regular $T_f(\varphi)=\int_\Omega f\varphi$.

## Teorema

A delta de Dirac em um ponto $x_0\in\Omega$ é $\delta_{x_0}(\varphi)=\varphi(x_0)$, que é linear e contínua de ordem 0.

### Esboço da demonstração

**Demonstração da continuidade para $\delta_{x_0}$:** $|\delta_{x_0}(\varphi)|=|\varphi(x_0)|\le\sup_K|\varphi|$ para qualquer compacto $K$ que contenha $x_0$.

## Exemplo resolvido

Para a distribuição em dois pontos $T=a\delta_0+b\delta_1$ com $a=3$ e $b=1$ e função teste $\varphi(x)=x^2+10$, a ação é $T(\varphi)=3\varphi(0)+1\varphi(1)=3\cdot10+11=41$.

## Ordem, derivadas de multi-índice e suporte

Toda distribuição tem uma **ordem** local, o menor inteiro $k$ admitido na estimativa de continuidade. As derivadas aumentam a ordem: se $T$ tem ordem $k$, então $\partial^\alpha T$ tem ordem no máximo $k+|\alpha|$, e a derivada direcional é definida por $(\partial_jT)(\varphi)=-T(\partial_j\varphi)$. A distribuição $D^\alpha\delta_0$ tem ordem $|\alpha|$, onde $|\alpha|=\alpha_1+\cdots+\alpha_n$ é o grau total do multi-índice. Um multi-índice $(k_1,k_2)=(0,4)$ em $\mathbb{R}^2$ fornece, portanto, $D^{(0,4)}\delta_0$ de ordem $0+4=4$. O **suporte** de $T$ é o complemento do maior conjunto aberto no qual $T$ se anula: $x\notin\operatorname{supp}T$ se, e somente se, existe uma vizinhança $U$ de $x$ com $T(\varphi)=0$ para toda $\varphi\in C_c^\infty(U)$. O suporte de $\delta_{x_0}$ é o conjunto unitário $\{x_0\}$, o suporte de $\delta_0-\delta_1$ é $\{0,1\}$, e uma combinação linear finita de distribuições com suporte em pontos tem suporte finito.

## Operações sobre distribuições

As distribuições formam um espaço vetorial que contém $C_c^\infty(\Omega)$ com o emparelhamento $T_f(\varphi)=\int f\varphi$. A multiplicação por uma função suave $f$ é definida por $(fT)(\varphi)=T(f\varphi)$ e satisfaz a regra do produto $(fT)'=f'T+fT'$. Derivar a distribuição delta fornece $\delta'(\varphi)=-\varphi'(0)$: para $\varphi(x)=a x^2+b x+c$ com $a=-4$, $b=12$ e $c=-12$, $\varphi'(0)=12$, logo $\delta'(\varphi)=-12$. O produto $f\delta_0$ é igual a $f(0)\delta_0$ porque $(f\delta_0)(\varphi)=\delta_0(f\varphi)=f(0)\varphi(0)$. Em geral, as distribuições não podem ser multiplicadas entre si: o produto $\delta_0^2$ não está definido, pois não há maneira consistente de calcular o produto de dois objetos singulares com suporte em pontos. A multiplicação por funções suaves, a diferenciação, a restrição a subconjuntos abertos e a convolução sob condições de suporte são as operações bem definidas.

## Contraexemplo

A função $f(x)=1/x$ em $\mathbb{R}$ não é localmente integrável perto de 0, pois $\int_{-1}^1|1/x|\,dx=\infty$, de modo que ela não define uma distribuição regular por meio de uma integral de Lebesgue. Pode-se definir uma distribuição de valor principal $\operatorname{PV}(1/x)(\varphi)=\lim_{\varepsilon\to0}\int_{|x|>\varepsilon}\varphi(x)/x\,dx$ para funções teste, mas isso exige uma construção por limite e não é uma distribuição regular proveniente de uma função $L^1_{\mathrm{loc}}$. Isso mostra que a aplicação $f\mapsto T_f$ das funções localmente integráveis não é sobrejetora sobre todas as distribuições.

### Erro comum

Tratar uma distribuição como uma função pontual, por exemplo escrevendo $\delta(x)$ como infinito em 0 e zero nos demais pontos, ou multiplicando duas deltas. Produtos pontuais de distribuições singulares não estão definidos na teoria das distribuições; trabalha-se, em vez disso, por meio do emparelhamento com funções teste.

## Conceitos relacionados

Esta aula se apoia em Funções teste e integração de Lebesgue. Ela prepara Derivadas distribucionais, Distribuições temperadas e as soluções fundamentais de operadores diferenciais.
