# Simplectomorfismos e funções geradoras

Uma mudança de coordenadas no espaço de fase preserva a forma das equações de Hamilton para toda hamiltoniana precisamente quando é um simplectomorfismo: um difeomorfismo que puxa a forma simplética de volta para si mesma. Diferentemente das transformações gerais de coordenadas no espaço de configuração, os simplectomorfismos misturam posições e momentos livremente, preservando áreas simpléticas e colchetes de Poisson canônicos. As funções geradoras transformam as equações diferenciais parciais não lineares de um simplectomorfismo em um único potencial escalar cujas derivadas parciais mistas satisfazem uma condição de não degeneração.

## Condição jacobiana simplética e Sp(2n, R)

Um difeomorfismo suave $\Phi \colon (M_1, \omega_1) \to (M_2, \omega_2)$ é um simplectomorfismo quando $\Phi^{*}\omega_2 = \omega_1$. Em coordenadas de Darboux em $\mathbb{R}^{2n}$ com matriz simplética $J = \begin{pmatrix} 0 & I_n \\ -I_n & 0 \end{pmatrix}$, a matriz jacobiana $S = D\Phi(q, p)$ satisfaz a identidade do grupo simplético $S^{T} J S = J$ em todo ponto. Tomando determinantes, obtém-se $(\det S)^2 = 1$; de fato, toda matriz simplética satisfaz $\det S = +1$ (demonstrado via o pfaffiano de $\Phi^{*}\omega^n = \omega^n$), de modo que os simplectomorfismos preservam automaticamente a orientação e o volume.

## Preservação dos colchetes de Poisson e das equações de Hamilton

Se $\Phi$ é um simplectomorfismo, então o pullback preserva os colchetes de Poisson: $\{f \circ \Phi, g \circ \Phi\}_1 = \{f, g\}_2 \circ \Phi$. Em coordenadas canônicas $(Q(q, p), P(q, p)) = \Phi(q, p)$, essa condição é equivalente às relações fundamentais de colchetes $\{Q^i, Q^j\} = 0$, $\{P_i, P_j\} = 0$ e $\{Q^i, P_j\} = \delta^i_j$. Consequentemente, as equações de Hamilton nas novas coordenadas mantêm sua estrutura canônica com hamiltoniana transformada $\tilde{H} = H \circ \Phi^{-1}$.

## Funções geradoras dos quatro tipos clássicos

Como $\Phi^{*}\omega_0 = \omega_0$ significa $d\bigl(\sum p_i\,dq^i - \sum P_i\,dQ^i\bigr) = 0$, o lema de Poincaré fornece localmente uma função geradora escalar $F_1(q, Q)$ satisfazendo $\sum p_i\,dq^i - \sum P_i\,dQ^i = dF_1$, o que resulta em $p_i = \partial F_1/\partial q^i$ e $P_i = -\partial F_1/\partial Q^i$ sempre que $\det(\partial^2 F_1 / \partial q^i \partial Q^j) \neq 0$. As transformadas de Legendre de $F_1$ produzem os três tipos clássicos restantes: $F_2(q, P)$ com $p_i = \partial F_2/\partial q^i$ e $Q^i = \partial F_2/\partial P_i$, $F_3(p, Q)$ e $F_4(p, P)$. Geometricamente, o gráfico de $\Phi$ é uma subvariedade lagrangiana de $(M_1 \times M_2, \pi_1^{*}\omega_1 - \pi_2^{*}\omega_2)$.

## Definição

Sejam $(M_1, \omega_1)$ e $(M_2, \omega_2)$ variedades simpléticas. Um difeomorfismo $\Phi \colon M_1 \to M_2$ é um **simplectomorfismo** (ou **transformação canônica**) se $\Phi^{*}\omega_2 = \omega_1$. Em $\mathbb{R}^{2n}$ com $\omega_0 = \sum_{i=1}^n dq^i \wedge dp_i$, uma aplicação linear $S \in \mathrm{GL}(2n, \mathbb{R})$ pertence ao **grupo simplético** $\mathrm{Sp}(2n, \mathbb{R})$ se $S^{T} J S = J$. Uma **função geradora de tipo 2** $F_2(q, P)$ é uma função escalar suave com $\det(\partial^2 F_2/\partial q^i \partial P_j) \neq 0$ que define $(q, p) \mapsto (Q, P)$ implicitamente por meio de
$$p_i = \frac{\partial F_2}{\partial q^i}(q, P), \qquad Q^i = \frac{\partial F_2}{\partial P_i}(q, P).$$

## Teorema

Seja $F_2(q, P)$ uma função suave em um subconjunto aberto de $\mathbb{R}^n \times \mathbb{R}^n$ cuja matriz hessiana mista $H_{ij} = \frac{\partial^2 F_2}{\partial q^i \partial P_j}$ é invertível em $(q_0, P_0)$. Então as equações $p_i = \partial F_2/\partial q^i$ e $Q^i = \partial F_2/\partial P_i$ definem localmente um simplectomorfismo $\Phi(q, p) = (Q, P)$ satisfazendo $\sum_{i=1}^n dQ^i \wedge dP_i = \sum_{i=1}^n dq^i \wedge dp_i$.

## Demonstração

Considere a aplicação $G(q, P) = (q, \nabla_q F_2(q, P))$. Sua matriz jacobiana em relação a $(q, P)$ é triangular inferior em blocos, com bloco identidade $I_n$ e bloco inferior direito $H_{ij} = \partial^2 F_2/\partial q^i \partial P_j$. Como $\det H \neq 0$ em $(q_0, P_0)$, o teorema da função inversa garante uma inversa local suave $(q, p) \mapsto (q, P(q, p))$. Substituindo em $Q^i = \partial F_2/\partial P_i$, obtém-se uma aplicação suave $\Phi(q, p) = (Q(q, p), P(q, p))$.

Agora calcule a derivada exterior da 1-forma $\eta = \sum_{i=1}^n p_i\,dq^i + \sum_{i=1}^n Q^i\,dP_i$. Pelas equações que a definem, $\eta = dF_2(q, P)$. Tomando a derivada exterior, obtém-se
$$0 = d^2 F_2 = d\eta = \sum_{i=1}^{n} dp_i \wedge dq^i + \sum_{i=1}^{n} dQ^i \wedge dP_i.$$
Reorganizando com $dp_i \wedge dq^i = -dq^i \wedge dp_i$, obtém-se
$$\sum_{i=1}^{n} dQ^i \wedge dP_i = \sum_{i=1}^{n} dq^i \wedge dp_i,$$
logo $\Phi^{*}\omega_0 = \omega_0$. Como $\Phi^{*}\omega_0^n = \omega_0^n \neq 0$, $D\Phi$ é invertível e $\Phi$ é um simplectomorfismo local.

## Exemplo resolvido

Considere a função geradora de tipo 2 em $\mathbb{R}^2$ dada por $F_2(q, P) = 3qP + 2q^2 + 5P^2$. Sua derivada segunda mista é $\partial^2 F_2/\partial q \partial P = 3 \neq 0$, de modo que o teorema se aplica globalmente. Calculando as relações canônicas:
$$p = \frac{\partial F_2}{\partial q} = 3P + 4q, \qquad Q = \frac{\partial F_2}{\partial P} = 3q + 10P.$$
Resolvendo para $(Q, P)$ em termos de $(q, p)$, obtém-se $P = \frac{1}{3}(p - 4q)$ e $Q = 3q + \frac{10}{3}(p - 4q) = -\frac{31}{3}q + \frac{10}{3}p$.
Verificando o determinante jacobiano (equivalente a $S^T J S = J$ para $n = 1$):
$$\det D\Phi = \left(-\frac{31}{3}\right)\left(\frac{1}{3}\right) - \left(\frac{10}{3}\right)\left(-\frac{4}{3}\right) = \frac{-31 + 40}{9} = \frac{9}{9} = 1.$$
Calculando em $(q, p) = (1, 10)$, obtém-se $P = 2$ e $Q = 23$.

## Contraexemplo

Abandonar a invertibilidade da hessiana mista quebra o teorema. Tome $F_2(q, P) = q^2 + P^2$ em $\mathbb{R}^2$. Aqui $\partial^2 F_2/\partial q \partial P = 0$. As relações $p = 2q$ e $Q = 2P$ não podem ser resolvidas para $P$ como função de $(q, p)$: em vez disso, elas restringem $(q, p)$ à reta $p = 2q$ e deixam $P$ indeterminado, de modo que não existe nenhuma aplicação local $(q, p) \mapsto (Q, P)$. De modo análogo, para $n = 2$ a transformação que preserva volume $(Q^1, Q^2, P_1, P_2) = (2q^1, q^2/2, 2p_1, p_2/2)$ tem $\det S = 1$, mas $\{Q^1, P_1\} = 4 \neq 1$, o que prova que $\det S = 1$ sozinho não garante a simplecticidade quando $n \ge 2$.

### Erro comum

Os estudantes frequentemente verificam apenas $\det(D\Phi) = 1$ para afirmar que uma transformação no espaço de fase quadridimensional é canônica. Embora $\mathrm{Sp}(2, \mathbb{R}) = \mathrm{SL}(2, \mathbb{R})$ em duas dimensões, para $n \ge 2$ o grupo simplético $\mathrm{Sp}(2n, \mathbb{R})$ tem dimensão $n(2n+1)$, que é estritamente menor que $\dim \mathrm{SL}(2n, \mathbb{R}) = 4n^2 - 1$; é preciso verificar a identidade matricial completa $S^{T} J S = J$ ou todos os colchetes de Poisson canônicos.

## Conceitos relacionados

Esta aula se baseia no teorema de Darboux e em coordenadas canônicas locais, bem como em colchetes de Poisson e variedades de Poisson. Ela fornece a base para subvariedades lagrangianas e para a geometria de Hamilton-Jacobi.
