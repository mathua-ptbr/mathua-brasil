# Subvariedades lagrangianas e geometria de Hamilton-Jacobi

Entre todas as subvariedades de uma variedade simplética de dimensão $2n$, as maximais nas quais a forma simplética se anula identicamente têm dimensão exatamente $n$ e são chamadas de subvariedades lagrangianas. Elas unificam objetos aparentemente distintos da mecânica clássica e da física semiclássica: seções nulas e fibras cotangentes de $T^{*}Q$, gráficos de um-formas exatas $dS$, gráficos de simplectomorfismos em espaços produto e toros invariantes de sistemas integráveis. Na teoria de Hamilton-Jacobi, resolver $H(q, \partial S/\partial q) = E$ geometricamente significa encontrar uma subvariedade lagrangiana $\Lambda = \operatorname{graph}(dS)$ contida na hipersuperfície de energia $H^{-1}(E)$.

## Complementos simpléticos e subespaços isotrópicos

Seja $(V, \omega)$ um espaço vetorial simplético de dimensão $2n$ e $W \subset V$ um subespaço linear. Seu **complemento ortogonal simplético** é $W^{\omega} = \{v \in V : \omega(v, w) = 0 \text{ para todo } w \in W\}$. Como $\omega$ é não degenerada, vale a identidade de dimensões $\dim W + \dim W^{\omega} = 2n$, embora $W \cap W^{\omega}$ não precise ser trivial. Um subespaço é **isotrópico** quando $W \subset W^{\omega}$ (o que força $\dim W \le n$), **coisotrópico** quando $W^{\omega} \subset W$ ($\dim W \ge n$) e **lagrangiano** quando $W = W^{\omega}$ (o que força $\dim W = n$).

## Gráficos de um-formas fechadas em fibrados cotangentes

No fibrado cotangente $T^{*}Q$ com a um-forma tautológica $\theta = \sum_{i=1}^n p_i\,dq^i$ e $\omega = -d\theta$, qualquer um-forma suave $\alpha \in \Omega^1(Q)$ define uma seção $\sigma_\alpha \colon Q \to T^{*}Q$ cuja imagem é uma subvariedade $n$-dimensional $\Lambda_\alpha = \sigma_\alpha(Q)$. Pela propriedade que define a um-forma tautológica, $\sigma_\alpha^{*}\theta = \alpha$, logo $\sigma_\alpha^{*}\omega = -d(\sigma_\alpha^{*}\theta) = -d\alpha$. Assim, $\Lambda_\alpha$ é uma subvariedade lagrangiana se e somente se $d\alpha = 0$; localmente, $\alpha = dS$ para uma função geradora $S(q)$ em $Q$.

## Equação geométrica de Hamilton-Jacobi

Suponha que $\Lambda = \operatorname{graph}(dS) \subset T^{*}Q$ esteja contida em um conjunto de nível regular $H^{-1}(E)$ de um hamiltoniano $H$. Como $dH$ se anula em $T\Lambda$ e $\Lambda$ é lagrangiana, o campo vetorial hamiltoniano $X_H$ é automaticamente tangente a $\Lambda$: para todo $v \in T_x\Lambda$, $\omega(X_H, v) = dH(v) = 0$, logo $X_H \in (T_x\Lambda)^{\omega} = T_x\Lambda$. Portanto, o fluxo de Hamilton preserva $\Lambda$ e se projeta em curvas integrais sobre $Q$ que resolvem $\dot{q}^i = \frac{\partial H}{\partial p_i}(q, \nabla S(q))$, reduzindo a EDO de dimensão $2n$ no espaço de fase a uma EDO de primeira ordem de dimensão $n$ no espaço de configuração.

## Definição

Seja $(M, \omega)$ uma variedade simplética de dimensão $2n$. Uma subvariedade imersa $i \colon L \hookrightarrow M$ é **isotrópica** se $i^{*}\omega = 0$ e **lagrangiana** se $i^{*}\omega = 0$ e $\dim L = n$. Equivalentemente, em todo $x \in L$, o espaço tangente $T_x L$ é igual ao seu complemento simplético $(T_x L)^{\omega}$ dentro de $(T_x M, \omega_x)$.

## Teorema

Seja $Q$ uma variedade suave $n$-dimensional com fibrado cotangente simplético canônico $(T^{*}Q, \omega = -d\theta)$.
1. Para qualquer um-forma suave $\alpha \in \Omega^1(Q)$, o gráfico $\Lambda_\alpha = \{(q, \alpha_q) : q \in Q\}$ é lagrangiano em $T^{*}Q$ se e somente se $d\alpha = 0$.
2. Se uma subvariedade lagrangiana $L \subset T^{*}Q$ está contida em um conjunto de nível $H^{-1}(E)$ de $H \in C^{\infty}(T^{*}Q)$, então o campo vetorial hamiltoniano $X_H$ é tangente a $L$ em todo ponto de $L$.

## Demonstração

Para (1), seja $\sigma_\alpha \colon Q \to T^{*}Q$ a seção $q \mapsto (q, \alpha_q)$, que é um mergulho sobre $\Lambda_\alpha$ com $\dim \Lambda_\alpha = \dim Q = n$. Pela definição da um-forma tautológica $\theta$, para qualquer $v \in T_q Q$ temos $(\sigma_\alpha^{*}\theta)_q(v) = \theta_{\sigma_\alpha(q)}(d\sigma_\alpha(v)) = \alpha_q(d\pi(d\sigma_\alpha(v))) = \alpha_q(v)$, pois $\pi \circ \sigma_\alpha = \mathrm{id}_Q$. Tomando a derivada exterior, obtemos
$$\sigma_\alpha^{*}\omega = \sigma_\alpha^{*}(-d\theta) = -d(\sigma_\alpha^{*}\theta) = -d\alpha.$$
Portanto, $\sigma_\alpha^{*}\omega = 0$ se e somente se $d\alpha = 0$.

Para (2), tome qualquer $x \in L$ e qualquer $v \in T_x L$. Como $L \subset H^{-1}(E)$, a função $H$ é constante ao longo de $L$, logo $dH_x(v) = 0$. Pela definição de $X_H$, $\omega_x(X_H(x), v) = dH_x(v) = 0$ para todo $v \in T_x L$. Assim, $X_H(x) \in (T_x L)^{\omega}$. Como $L$ é lagrangiana, $(T_x L)^{\omega} = T_x L$, logo $X_H(x) \in T_x L$.

## Exemplo resolvido

Considere $T^{*}\mathbb{R}^2 \cong \mathbb{R}^4$ com $\omega = dq^1 \wedge dp_1 + dq^2 \wedge dp_2$ e a um-forma $\alpha = (3(q^1)^2 + 2q^2)\,dq^1 + (2q^1 + 5)\,dq^2$. Verificando a condição de fechamento:
$$d\alpha = \left(\frac{\partial(2q^1 + 5)}{\partial q^1} - \frac{\partial(3(q^1)^2 + 2q^2)}{\partial q^2}\right) dq^1 \wedge dq^2 = (2 - 2)\,dq^1 \wedge dq^2 = 0.$$
Logo, $\Lambda_\alpha$ é lagrangiana com potencial $S(q^1, q^2) = (q^1)^3 + 2q^1 q^2 + 5q^2$. Em $(q^1, q^2) = (2, 1)$, o ponto em $\Lambda_\alpha$ tem momento $p = (14, 9)$ e vetores de base tangentes $u_1 = (1, 0, 12, 2)$ e $u_2 = (0, 1, 2, 0)$ na ordem $(q^1, q^2, p_1, p_2)$. Verificar $\omega(u_1, u_2) = (1\cdot 2 - 12\cdot 0) + (0\cdot 0 - 2\cdot 1) = 2 - 2 = 0$ confirma a isotropia.

## Contraexemplo

Se $L$ é isotrópica de dimensão estritamente menor que $n$ (não lagrangiana), o item (2) falha: $X_H$ não precisa ser tangente a $L$ mesmo quando $L \subset H^{-1}(E)$. Em $T^{*}\mathbb{R}^2$ com $H = \frac{1}{2}(p_1^2 + p_2^2)$, tome a curva isotrópica unidimensional $L = \{(q^1, 0, 0, 1) : q^1 \in \mathbb{R}\} \subset H^{-1}(1/2)$. Seu espaço tangente é gerado por $\partial_{q^1}$ e $i^{*}\omega = 0$, mas ao longo de $L$ temos $X_H = p_1\partial_{q^1} + p_2\partial_{q^2} = \partial_{q^2} \notin T L$. De modo análogo, para a um-forma não fechada $\beta = q^2\,dq^1$ em $\mathbb{R}^2$, $d\beta = -dq^1 \wedge dq^2 \neq 0$, logo $\Lambda_\beta = \{(q^1, q^2, q^2, 0)\}$ é bidimensional, mas não é lagrangiana, pois $\sigma_\beta^{*}\omega = dq^1 \wedge dq^2 \neq 0$.

### Erro comum

Os estudantes frequentemente pensam que toda subvariedade lagrangiana de $T^{*}Q$ é globalmente um gráfico $p = dS(q)$ sobre o espaço de configuração $Q$. Mesmo para o oscilador harmônico unidimensional, a elipse de energia $p^2 + q^2 = 2E$ é uma subvariedade lagrangiana compacta de $T^{*}\mathbb{R}$ que não se projeta difeomorficamente sobre $Q$ nos pontos de retorno $p = 0$, onde ocorrem singularidades de cáustica e a representação por gráfico se divide em dois ramos.

## Conceitos relacionados

Esta aula se baseia em Simplectomorfismos e funções geradoras. Ela fornece um arcabouço geométrico para a teoria de Hamilton-Jacobi e a quantização semiclássica.
