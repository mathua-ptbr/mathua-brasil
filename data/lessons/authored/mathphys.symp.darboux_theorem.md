# Teorema de Darboux e coordenadas canônicas locais

A geometria riemanniana possui invariantes locais como a curvatura seccional e a curvatura escalar que impedem que duas métricas sejam localmente isométricas a menos que seus tensores de curvatura coincidam. A geometria simplética se comporta de maneira radicalmente diferente: o teorema de Darboux estabelece que toda variedade simplética de dimensão $2n$ é localmente simplectomorfa ao espaço de fase euclidiano padrão $(\mathbb{R}^{2n}, \omega_0)$. Fisicamente, isso significa que em torno de qualquer ponto do espaço de fase pode-se sempre escolher posições generalizadas locais e momentos conjugados nos quais as equações de Hamilton assumem sua forma canônica universal, sem qualquer obstrução de curvatura local.

## Ausência de invariantes simpléticos locais

Como todas as variedades simpléticas de dimensão $2n$ são idênticas em vizinhanças suficientemente pequenas, a geometria simplética não possui tensor de curvatura local. Toda distinção não trivial entre variedades simpléticas de mesma dimensão é global ou topológica, como o volume simplético, a classe de cohomologia $[\omega]$ ou a largura de não esmagamento de Gromov. Em mecânica, coordenadas não canônicas (por exemplo, coordenadas de momento magnético em que $\omega = dq \wedge dp + B(q)\,dq^1 \wedge dq^2$) podem sempre ser transformadas localmente de volta em coordenadas canônicas, desde que o campo magnético satisfaça a condição de fechamento $dB = 0$.

## O truque de homotopia de Moser e fluxos dependentes do tempo

As demonstrações modernas do teorema de Darboux usam o método do caminho de Moser. Dadas duas formas simpléticas $\omega_0$ e $\omega_1$ que coincidem em um ponto $x_0$, interpola-se linearmente por $\omega_t = (1-t)\omega_0 + t\omega_1$ para $t \in [0,1]$. Encolhe-se a vizinhança de $x_0$ até que $\omega_t$ permaneça não degenerada para todo $t \in [0,1]$. Como $d(\omega_1 - \omega_0) = 0$, o lema de Poincaré em uma bola contrátil fornece uma 1-forma $\alpha$ com $\omega_1 - \omega_0 = d\alpha$ e $\alpha_{x_0} = 0$. Resolver a equação algébrica linear $\iota_{X_t}\omega_t = -\alpha$ define um campo vetorial dependente do tempo $X_t$ cujo fluxo $\psi_t$ satisfaz $\psi_t^{*}\omega_t = \omega_0$, de modo que $\psi_1$ puxa $\omega_1$ de volta para $\omega_0$.

## Construção de cartas canônicas locais

Para construir coordenadas de Darboux explícitas em torno de $x_0$, primeiro aplica-se a diagonalização simplética linear em $T_{x_0} M$ de modo que, em coordenadas iniciais $(x^1, \dots, x^n, y_1, \dots, y_n)$ centradas em $x_0$, a forma $\omega$ coincida em $x_0$ com $\omega_0 = \sum_{i=1}^n dx^i \wedge dy_i$. Em seguida, integra-se o campo vetorial de Moser $X_t$ de $t = 0$ a $t = 1$ (ou aplica-se a construção indutiva de coordenadas usando um fluxo hamiltoniano). As coordenadas puxadas $(q^i, p_i) = (x^i \circ \psi_1^{-1}, y_i \circ \psi_1^{-1})$ satisfazem $\omega = \sum_{i=1}^n dq^i \wedge dp_i$ em toda uma vizinhança $U$ de $x_0$.

## Definição

Seja $(M, \omega)$ uma variedade simplética de dimensão $2n$. Uma carta de coordenadas locais $(U, (q^1, \dots, q^n, p_1, \dots, p_n))$ em torno de $x_0 \in M$ é chamada de **carta de Darboux** (ou **sistema de coordenadas canônicas**) se em $U$,
$$\omega|_U = \sum_{i=1}^{n} dq^i \wedge dp_i.$$
As coordenadas $q^i$ e $p_i$ são chamadas de coordenadas canonicamente conjugadas.

## Teorema

**Teorema de Darboux.** Seja $(M, \omega)$ uma variedade simplética suave de dimensão $2n$ e seja $x_0 \in M$. Existe uma vizinhança aberta $U$ de $x_0$ e um difeomorfismo $\varphi \colon U \to V \subset \mathbb{R}^{2n}$ com $\varphi(x_0) = 0$ tal que
$$\varphi^{*}\omega_0 = \omega|_U, \qquad \omega_0 = \sum_{i=1}^{n} dq^i \wedge dp_i.$$

## Demonstração

Escolha uma carta inicial em torno de $x_0$ que leve $x_0$ a $0 \in \mathbb{R}^{2n}$ na qual $\omega_0 = \sum_{i=1}^n dx^i \wedge dy_i$ satisfaça $\omega|_{0} = \omega_0|_{0}$ (possível pela álgebra linear simplética em $T_{x_0}M$). Defina a família de 2-formas fechadas $\omega_t = \omega_0 + t(\omega - \omega_0)$ para $t \in [0, 1]$. Na origem, $\omega_t|_0 = \omega_0|_0$ é não degenerada para todo $t \in [0, 1]$; pela continuidade do determinante e pela compacidade de $[0, 1]$, existe uma bola convexa $B$ em torno de 0 na qual $\omega_t$ é não degenerada para todo $t \in [0, 1]$.

Como $d(\omega - \omega_0) = 0$ na bola estrelada $B$, o lema de Poincaré fornece uma 1-forma suave $\alpha$ em $B$ com $d\alpha = \omega - \omega_0$; subtrair a 1-forma constante $\alpha|_0$ preserva $d\alpha$ e garante $\alpha|_0 = 0$. Como $\omega_t$ é não degenerada em $B$, existe um único campo vetorial suave dependente do tempo $X_t$ em $B$ que resolve $\iota_{X_t}\omega_t = -\alpha$, com $X_t(0) = 0$. Pela compacidade de $[0, 1]$ e $X_t(0) = 0$, existe uma vizinhança menor $U \subset B$ de 0 na qual o fluxo $\psi_t$ de $X_t$ existe para todo $t \in [0, 1]$ e permanece em $B$. Derivando $\psi_t^{*}\omega_t$ pela fórmula mágica de Cartan, obtém-se:
$$\frac{d}{dt}(\psi_t^{*}\omega_t) = \psi_t^{*}\!\left(\mathcal{L}_{X_t}\omega_t + \frac{d\omega_t}{dt}\right) = \psi_t^{*}\!\left(d(\iota_{X_t}\omega_t) + \iota_{X_t}d\omega_t + \omega - \omega_0\right) = \psi_t^{*}(-d\alpha + 0 + d\alpha) = 0.$$
Portanto $\psi_1^{*}\omega = \psi_1^{*}\omega_1 = \psi_0^{*}\omega_0 = \omega_0$ em $U$. Tomando $\varphi = \psi_1^{-1}$ em $\psi_1(U)$, obtém-se $\varphi^{*}\omega_0 = \omega$.

## Exemplo resolvido

Considere a 2-forma simplética em $\mathbb{R}^2$ dada por $\omega = (1 + 2x)\,dx \wedge dy$ no semiplano aberto $x > -1/2$, que é fechada (toda 2-forma em $\mathbb{R}^2$ é fechada) e não degenerada, pois $1 + 2x > 0$. Para encontrar coordenadas de Darboux explícitas $(q, p)$ que satisfaçam $dq \wedge dp = (1 + 2x)\,dx \wedge dy$, tome $p = y$ e resolva $dq = (1 + 2x)\,dx$. Integrando, obtém-se $q(x, y) = x + x^2$ com $q(0, 0) = 0$. Verificando o produto exterior:
$$dq \wedge dp = (1 + 2x)\,dx \wedge dy = \omega.$$
No ponto $(x, y) = (2, 3)$, a coordenada de Darboux é $q = 2 + 2^2 = 6$, enquanto o determinante jacobiano de $(x, y) \mapsto (q, p)$ é $\partial(q, p)/\partial(x, y) = 1 + 2x = 5$, coincidindo com a densidade de área de $\omega$.

## Contraexemplo

Se a condição de fechamento $d\omega = 0$ for abandonada em uma variedade de dimensão $2n \ge 4$, o teorema de Darboux falha. Em $\mathbb{R}^4$ com coordenadas $(x^1, x^2, y_1, y_2)$, tome $\omega = (1 + (x^2)^2)\,dx^1 \wedge dy_1 + dx^2 \wedge dy_2$. Ela é não degenerada em todo o $\mathbb{R}^4$, mas $d\omega = 2x^2\,dx^2 \wedge dx^1 \wedge dy_1 \neq 0$. Como qualquer pullback $\varphi^{*}(dq^1 \wedge dp_1 + dq^2 \wedge dp_2)$ é automaticamente fechado ($d(\varphi^{*}\omega_0) = \varphi^{*}(d\omega_0) = 0$), nenhum difeomorfismo local $\varphi$ pode transformar $\omega$ em $\omega_0$.

### Erro comum

Os estudantes às vezes inferem do teorema de Darboux que toda variedade simplética é globalmente simplectomorfa a $\mathbb{R}^{2n}$ ou a $T^{*}Q$. O teorema de Darboux é estritamente local: o fluxo de Moser só integra até $t = 1$ em uma vizinhança suficientemente pequena onde $\omega_t$ permanece não degenerada e $\omega - \omega_0$ é exata. Variedades simpléticas compactas como $S^2$ ou $T^2$ nunca podem ser globalmente simplectomorfas a $\mathbb{R}^2$.

## Conceitos relacionados

Esta aula se baseia em Variedades simpléticas e 2-formas não degeneradas e Derivada de Lie e fluxos. Ela fornece a base para Simplectomorfismos e funções geradoras.
