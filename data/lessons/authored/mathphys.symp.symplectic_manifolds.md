# Variedades simpléticas e formas duplas não degeneradas

A mecânica hamiltoniana clássica se desenvolve em um espaço de fase de posições generalizadas e momentos conjugados, no qual as áreas em planos de posição-momento permanecem invariantes sob a evolução temporal. Uma variedade simplética isola a estrutura geométrica exata por trás dessa lei de conservação: uma variedade diferenciável equipada com uma forma diferencial dupla fechada e não degenerada. Diferentemente de uma métrica riemanniana, que mede comprimentos e ângulos de forma simétrica, uma forma simplética emparelha vetores tangentes de maneira antissimétrica e força a dimensão do ambiente a ser par, ao mesmo tempo que identifica canonicamente vetores tangentes com covetores.

## Emparelhamentos antissimétricos e dimensão par

Em qualquer espaço vetorial real de dimensão finita $V$, uma forma bilinear antissimétrica $\omega \colon V \times V \to \mathbb{R}$ satisfaz $\omega(u, v) = -\omega(v, u)$ e é não degenerada quando $\omega(u, v) = 0$ para todo $v \in V$ implica $u = 0$. Representar $\omega$ em uma base produz uma matriz real antissimétrica $A = -A^{T}$ cujo determinante satisfaz $\det(A) = \det(A^{T}) = (-1)^{\dim V} \det(A)$. Quando $\dim V$ é ímpar, $\det(A) = 0$ identicamente, de modo que a não degenerescência força $\dim V = 2n$. O espaço simplético padrão $(\mathbb{R}^{2n}, \omega_0)$ usa coordenadas $(q^1, \dots, q^n, p_1, \dots, p_n)$ com $\omega_0 = \sum_{i=1}^n dq^i \wedge dp_i$ (a convenção de sinal canônica da mecânica).

## Fechamento e o protótipo do fibrado cotangente

Passar de um espaço vetorial para uma variedade diferenciável $M$ exige tanto a não degenerescência pontual quanto a condição de fechamento diferencial $d\omega = 0$. O protótipo físico principal é o fibrado cotangente $M = T^{*}Q$ de uma variedade de configuração $Q$ de dimensão $n$. Ele carrega a um-forma tautológica canônica $\theta = \sum_{i=1}^n p_i\,dq^i$ (com unidades de ação, $\text{J}\cdot\text{s}$); sua derivada exterior define a forma simplética canônica $\omega = -d\theta = \sum_{i=1}^n dq^i \wedge dp_i$ (alguns textos usam $+d\theta = \sum dp_i \wedge dq^i$; os sinais devem ser fixados de forma consistente). O fechamento garante que a área simplética em torno de um laço contrátil depende apenas da classe de homologia envolvida e está na base da identidade de Jacobi para os colchetes de Poisson.

## Álgebra linear simplética e formas de volume

A não degenerescência induz o isomorfismo musical $\flat \colon TM \to T^{*}M$ dado por $v \mapsto \iota_v \omega = \omega(v, \cdot)$. Elevar a forma dupla à $n$-ésima potência exterior produz a forma de volume de Liouville $\Omega = \omega^{n}/n!$, que não se anula em nenhum ponto de uma variedade simplética de dimensão $2n$. Consequentemente, toda variedade simplética é automaticamente orientável e carrega uma medida canônica independente de qualquer escolha de métrica riemanniana.

## Definição

Uma **variedade simplética** é um par $(M, \omega)$ formado por uma variedade diferenciável $M$ de dimensão par $2n$ e uma forma dupla diferenciável $\omega \in \Omega^{2}(M)$ tal que:
1. **Fechamento**: $d\omega = 0$.
2. **Não degenerescência**: para todo $x \in M$ e todo $u \in T_x M$, se $\omega_x(u, v) = 0$ para todo $v \in T_x M$, então $u = 0$.

Em $\mathbb{R}^{2n}$ com coordenadas de Darboux $(q, p)$, adotamos a convenção $\omega_0 = \sum_{i=1}^n dq^i \wedge dp_i$, representada pela matriz em blocos $J = \begin{pmatrix} 0 & I_n \\ -I_n & 0 \end{pmatrix}$ de modo que $\omega_0(u, v) = u^{T} J v$.

## Teorema

Seja $(M, \omega)$ uma variedade simplética diferenciável de dimensão $2n$. Então a $2n$-forma $\omega^{n} = \omega \wedge \dots \wedge \omega$ ($n$ fatores) não se anula em nenhum ponto de $M$; em particular, $M$ é orientável e, se $M$ é compacta sem bordo, então a classe de cohomologia de de Rham $[\omega] \in H^{2}_{\mathrm{dR}}(M)$ é não nula.

## Demonstração

Fixe $x \in M$. Como $\omega_x$ é uma forma bilinear antissimétrica não degenerada em $T_x M$, uma redução simplética do tipo Gram-Schmidt produz uma base $(e_1, \dots, e_n, f_1, \dots, f_n)$ de $T_x M$ com base dual $(\alpha^1, \dots, \alpha^n, \beta^1, \dots, \beta^n)$ na qual $\omega_x = \sum_{i=1}^n \alpha^i \wedge \beta^i$. Expandindo a $n$-ésima potência exterior, todo termo que repete um índice se anula por antissimetria, enquanto as $n!$ permutações dos pares $(\alpha^i \wedge \beta^i)$ contribuem cada uma com o mesmo sinal, pois as formas duplas comutam sob o produto exterior. Assim,
$$\omega_x^{n} = n!\,\alpha^1 \wedge \beta^1 \wedge \dots \wedge \alpha^n \wedge \beta^n \neq 0.$$
Como $\omega^{n}$ é uma forma de topo global que não se anula em nenhum ponto, $M$ é orientável com $\int_M \omega^{n} > 0$ quando $M$ é compacta sem bordo. Se $\omega = d\eta$ fosse exata para uma um-forma global $\eta$, então $\omega^{n} = d(\eta \wedge \omega^{n-1})$ porque $d\omega = 0$; o teorema de Stokes em uma variedade compacta sem bordo forçaria $\int_M \omega^{n} = 0$, contradizendo a positividade. Portanto, $[\omega] \neq 0$ em $H^{2}_{\mathrm{dR}}(M)$.

## Exemplo resolvido

Considere $(\mathbb{R}^4, \omega_0)$ com $\omega_0 = dq^1 \wedge dp_1 + dq^2 \wedge dp_2$ e vetores tangentes $u = (2, -1, 3, 4)$ e $v = (5, 2, -2, 1)$ ordenados como $(q^1, q^2, p_1, p_2)$. Calcular o emparelhamento antissimétrico canônico fornece:
$$\omega_0(u, v) = (u_{q^1} v_{p_1} - u_{p_1} v_{q^1}) + (u_{q^2} v_{p_2} - u_{p_2} v_{q^2})$$
$$= (2(-2) - 3(5)) + ((-1)(1) - 4(2)) = (-4 - 15) + (-1 - 8) = -28.$$
Verificando a antissimetria, $\omega_0(v, u) = (5(3) - (-2)(2)) + (2(4) - 1(-1)) = 19 + 9 = 28 = -\omega_0(u, v)$.

## Contraexemplo

A esfera quadridimensional $S^4$ é compacta, orientável e de dimensão par, mas não admite estrutura simplética. Sua segunda cohomologia de de Rham se anula ($H^{2}_{\mathrm{dR}}(S^4) = 0$), de modo que toda forma dupla fechada em $S^4$ é exata; pelo teorema acima, qualquer forma dupla exata satisfaz $\int_{S^4} \omega^2 = 0$ e não pode ser não degenerada em nenhum ponto. Do mesmo modo, em $\mathbb{R}^4$ a forma dupla não degenerada $\tilde{\omega} = e^{q^2} dq^1 \wedge dp_1 + dq^2 \wedge dp_2$ falha no fechamento porque $d\tilde{\omega} = e^{q^2} dq^2 \wedge dq^1 \wedge dp_1 \neq 0$, o que quebra tanto a invariância de área de Stokes quanto a identidade de Jacobi.

### Erro comum

Os estudantes frequentemente tratam a não degenerescência em uma variedade de dimensão par como suficiente para uma estrutura simplética e negligenciam o fechamento $d\omega = 0$ (uma forma quase simplética). A não degenerescência pontual ainda produz uma forma de topo que não se anula em nenhum ponto $\omega^n$, de modo que uma forma quase simplética define uma orientação; no entanto, sem $d\omega = 0$ não existem coordenadas canônicas de Darboux locais e o colchete induzido falha na identidade de Jacobi.

## Conceitos relacionados

Esta aula se baseia em Fibrados tensoriais e formas diferenciais e em Dinâmica hamiltoniana e espaço de fase. Ela fornece a base para o Teorema de Darboux e coordenadas canônicas locais e para Campos vetoriais hamiltonianos e volume de Liouville.
