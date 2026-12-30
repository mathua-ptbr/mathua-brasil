# Colchetes de Poisson e variedades de Poisson

A mecânica hamiltoniana não exige uma dois-forma não degenerada ambiente para escrever as equações de movimento dos observáveis: o objeto algébrico essencial é o colchete de Poisson $\{f, g\}$, que transforma a álgebra dos observáveis suaves $C^{\infty}(M)$ em uma álgebra de Lie que simultaneamente age como derivação em cada argumento. Em uma variedade simplética, o colchete é induzido diretamente por $\omega$; de modo mais geral, as variedades de Poisson admitem colchetes degenerados cujo posto varia de ponto a ponto, abrangendo as equações de Euler do corpo rígido em $\mathfrak{so}(3)^{*}$ e sistemas de Lie-Poisson nos quais estruturas simpléticas não podem existir globalmente.

## Axiomas algébricos e a regra de Leibniz

Um colchete de Poisson em $C^{\infty}(M)$ é uma aplicação bilinear $\{\cdot, \cdot\} \colon C^{\infty}(M) \times C^{\infty}(M) \to C^{\infty}(M)$ que satisfaz a antissimetria, a identidade de Jacobi e a regra de derivação de Leibniz $\{f, gh\} = \{f, g\}h + g\{f, h\}$. Como o colchete é uma derivação em cada argumento, $\{f, g\}(x)$ depende apenas das derivadas primeiras $df_x$ e $dg_x$, de modo que todo colchete de Poisson é codificado por um campo bivetor antissimétrico contravariante $\Pi \in \Gamma(\bigwedge^2 TM)$ por meio de $\{f, g\} = \Pi(df, dg)$. Sob a convenção canônica da mecânica $\iota_{X_f}\omega = df$, fixamos $\{f, g\} = \omega(X_f, X_g) = X_g(f)$ de modo que $\{q^i, p_j\} = \delta^i_j$.

## Colchete de Poisson simplético e homomorfismo de álgebras de Lie

Seja $\omega = \sum_{i=1}^n dq^i \wedge dp_i$ e $\iota_{X_f}\omega = df$, de modo que $X_f = \sum_i ((\partial f/\partial p_i)\partial_{q^i} - (\partial f/\partial q^i)\partial_{p_i})$. Então, para $f = q^i$ e $g = p_j$, temos $X_{q^i} = -\partial_{p_i}$ e $X_{p_j} = \partial_{q^j}$. Portanto $\omega(X_{q^i}, X_{p_j}) = \omega(-\partial_{p_i}, \partial_{q^j}) = \delta^i_j$, enquanto $X_g(f) = X_{p_j}(q^i) = \delta^i_j$ e $-X_f(g) = \delta^i_j$. Assim, definir $\{f, g\} = \omega(X_f, X_g) = \sum_{i=1}^n (\frac{\partial f}{\partial q^i}\frac{\partial g}{\partial p_i} - \frac{\partial f}{\partial p_i}\frac{\partial g}{\partial q^i})$ fornece $\{q^i, p_j\} = \delta^i_j$ e $\dot{f} = X_H(f) = \{f, H\}$. Com essa convenção de sinal, a aplicação $f \mapsto -X_f$ (ou $f \mapsto X_f$ com a ordem oposta do colchete) é um homomorfismo de álgebras de Lie de $(C^{\infty}(M), \{\cdot, \cdot\})$ para $(\mathfrak{X}(M), [\cdot, \cdot])$: especificamente $[X_f, X_g] = -X_{\{f, g\}}$.

## Variedades de Poisson degeneradas e funções de Casimir

Quando o bivetor $\Pi$ perde posto, o colchete ainda é uma estrutura de Poisson válida desde que o colchete de Schouten-Nijenhuis $[\Pi, \Pi] = 0$, o que é equivalente à identidade de Jacobi. O exemplo canônico é o colchete de Lie-Poisson no dual $\mathfrak{g}^{*}$ de uma álgebra de Lie $\mathfrak{g}$, definido para $f, g \in C^{\infty}(\mathfrak{g}^{*})$ por $\{f, g\}(\mu) = \langle \mu, [df_\mu, dg_\mu] \rangle$. Funções não constantes $C \in C^{\infty}(M)$ que satisfazem $\{C, f\} = 0$ para todo $f$ são chamadas **funções de Casimir**; elas permanecem conservadas para todo hamiltoniano em $M$, como o momento angular total ao quadrado $C(\mathbf{L}) = L_1^2 + L_2^2 + L_3^2$ em $\mathfrak{so}(3)^{*}$.

## Definição

Uma **variedade de Poisson** é uma variedade suave $M$ equipada com um colchete $\mathbb{R}$-bilinear $\{\cdot, \cdot\} \colon C^{\infty}(M) \times C^{\infty}(M) \to C^{\infty}(M)$ tal que, para todos $f, g, h \in C^{\infty}(M)$:
1. **Antissimetria**: $\{f, g\} = -\{g, f\}$.
2. **Identidade de Jacobi**: $\{f, \{g, h\}\} + \{g, \{h, f\}\} + \{h, \{f, g\}\} = 0$.
3. **Regra de Leibniz**: $\{f, gh\} = \{f, g\}h + g\{f, h\}$.

Em uma variedade simplética $(M, \omega)$ com $\iota_{X_f}\omega = df$, o **colchete de Poisson simplético** induzido é $\{f, g\} = \omega(X_f, X_g) = X_g(f)$.

## Teorema

Seja $(M, \omega)$ uma variedade simplética com $\iota_{X_f}\omega = df$ e $\{f, g\} = \omega(X_f, X_g)$. Então:
1. $[X_f, X_g] = -X_{\{f, g\}}$ para todos $f, g \in C^{\infty}(M)$, e
2. $\{\cdot, \cdot\}$ satisfaz a identidade de Jacobi porque $d\omega = 0$.

## Demonstração

Para quaisquer funções suaves $f, g, h \in C^{\infty}(M)$, recorde a fórmula da derivada exterior para uma dois-forma $\omega$ aplicada a três campos vetoriais $X_f, X_g, X_h$:
$$d\omega(X_f, X_g, X_h) = X_f(\omega(X_g, X_h)) - X_g(\omega(X_f, X_h)) + X_h(\omega(X_f, X_g)) - \omega([X_f, X_g], X_h) + \omega([X_f, X_h], X_g) - \omega([X_g, X_h], X_f).$$
Primeiro verifique (1) usando a identidade de Cartan $\iota_{[X_f, X_g]}\omega = \mathcal{L}_{X_f}\iota_{X_g}\omega - \iota_{X_g}\mathcal{L}_{X_f}\omega$. Como $\mathcal{L}_{X_f}\omega = 0$ e $\iota_{X_g}\omega = dg$, obtemos
$$\iota_{[X_f, X_g]}\omega = \mathcal{L}_{X_f}(dg) = d(\mathcal{L}_{X_f}g) = d(X_f(g)) = d(-\{f, g\}) = \iota_{-X_{\{f, g\}}}\omega.$$
Pela não degenerescência de $\omega$, $[X_f, X_g] = -X_{\{f, g\}}$.

Para (2), substitua $\omega(X_g, X_h) = \{g, h\}$ e $[X_f, X_g] = -X_{\{f, g\}}$ na expansão de $d\omega(X_f, X_g, X_h)$. Observe que $X_f(\{g, h\}) = -\{f, \{g, h\}\}$ e $-\omega([X_f, X_g], X_h) = \omega(X_{\{f, g\}}, X_h) = \{\{f, g\}, h\} = -\{h, \{f, g\}\}$. Combinando todos os seis termos, obtém-se
$$d\omega(X_f, X_g, X_h) = -2\bigl(\{f, \{g, h\}\} + \{g, \{h, f\}\} + \{h, \{f, g\}\}\bigr).$$
Como $d\omega = 0$, a soma de Jacobi se anula identicamente.

## Exemplo resolvido

Em $\mathbb{R}^4$ com coordenadas canônicas $(q^1, q^2, p_1, p_2)$ e $\{q^i, p_j\} = \delta^i_j$, calcule $\{f, g\}$ para $f = 2q^1 p_2 - 3q^2 p_1$ e $g = (q^1)^2 + p_1^2 + 4q^2 p_2$ em $(q^1, q^2, p_1, p_2) = (1, 2, -1, 3)$.
Calcule as derivadas parciais:
- $\partial f/\partial q^1 = 2p_2 = 6$, $\partial f/\partial p_1 = -3q^2 = -6$, $\partial f/\partial q^2 = -3p_1 = 3$, $\partial f/\partial p_2 = 2q^1 = 2$.
- $\partial g/\partial q^1 = 2q^1 = 2$, $\partial g/\partial p_1 = 2p_1 = -2$, $\partial g/\partial q^2 = 4p_2 = 12$, $\partial g/\partial p_2 = 4q^2 = 8$.

Substitua em $\{f, g\} = \sum_{i=1}^2 (\frac{\partial f}{\partial q^i}\frac{\partial g}{\partial p_i} - \frac{\partial f}{\partial p_i}\frac{\partial g}{\partial q^i})$:
$$\{f, g\} = (6(-2) - (-6)(2)) + (3(8) - 2(12)) = (-12 + 12) + (24 - 24) = 0.$$
Os dois observáveis estão em involução em $(1, 2, -1, 3)$.

## Contraexemplo

A antissimetria e a regra de Leibniz não forçam a identidade de Jacobi. Em $\mathbb{R}^3$ com coordenadas $(x, y, z)$, defina um colchete por meio do bivetor antissimétrico $\tilde{\Pi} = \partial_x \wedge \partial_y + y\,\partial_y \wedge \partial_z + y\,\partial_z \wedge \partial_x$, obtendo $\{x, y\} = 1$, $\{y, z\} = y$ e $\{z, x\} = y$. Verificar a soma de Jacobi em $(x, y, z)$ fornece
$$\{x, \{y, z\}\} + \{y, \{z, x\}\} + \{z, \{x, y\}\} = \{x, y\} + \{y, y\} + \{z, 1\} = 1 + 0 + 0 = 1 \neq 0.$$
Assim, $\tilde{\Pi}$ é antissimétrico e uma biderivação, mas viola a identidade de Jacobi, de modo que não define uma variedade de Poisson.

### Erro comum

Muitos estudantes confundem o sinal entre $\dot{f} = \{f, H\}$ e $\dot{f} = \{H, f\}$ ao alternar entre as convenções $\iota_{X_H}\omega = dH$ e $\iota_{X_H}\omega = -dH$. Verifique sempre o sinal nas coordenadas canônicas $f = q$ com $H = p^2/(2m)$: fisicamente $\dot{q} = p/m = \partial H/\partial p$, de modo que, se $\{q, p\} = +1$, então $\{q, H\} = +p/m = \dot{q}$.

## Conceitos relacionados

Esta aula se baseia em Campos vetoriais hamiltonianos e volume de Liouville e Álgebras de Lie e colchete de Lie. Ela fornece a base para Simplectomorfismos e funções geradoras, Integrabilidade de Liouville-Arnold e toros invariantes e Ações de grupo hamiltonianas e aplicações momento equivariantes.
