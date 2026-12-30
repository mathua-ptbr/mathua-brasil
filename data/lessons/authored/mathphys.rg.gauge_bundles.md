# Fibrados principais, potenciais de gauge e derivadas covariantes

O eletromagnetismo e o Modelo Padrão da física de partículas compartilham uma única linguagem geométrica: a **teoria de gauge em fibrados principais $G$**. Um campo de matéria, como um quark ou um elétron, não assume valores em uma cópia global fixa de $\mathbb{C}^N$; em vez disso, seu espaço de fase interna ou de cor é uma fibra anexada a cada ponto do espaço-tempo $x \in M$; comparar valores em pontos vizinhos exige uma **conexão** (potencial de gauge) $A_\mu$ com valores na álgebra de Lie $\mathfrak{g}$ do grupo de estrutura $G$ ($\mathrm{U}(1)$, $\mathrm{SU}(2)$ ou $\mathrm{SU}(3)$). As transformações de gauge locais são simplesmente mudanças de trivialização local (seções do fibrado), o que explica por que $A_\mu$ se transforma de forma **não homogênea**, enquanto a **derivada covariante de gauge** $D_\mu\psi = (\partial_\mu + A_\mu)\psi$ se transforma de forma estritamente homogênea!

## Fibrados principais G, seções locais e funções de transição

Um **fibrado principal $G$** $\pi \colon P \to M$ é uma variedade diferenciável $P$ equipada com uma ação à direita livre de um grupo de Lie $G$ cujas órbitas são as fibras $P_x = \pi^{-1}(x) \cong G$ sobre o espaço-tempo $M$. Sobre uma cobertura aberta $\{U_\alpha\}$ de $M$, a escolha de seções locais $s_\alpha \colon U_\alpha \to P$ identifica $\pi^{-1}(U_\alpha) \cong U_\alpha \times G$. Nas interseções $U_\alpha \cap U_\beta$, duas seções se relacionam por uma **função de transição** (transformação de gauge) diferenciável $g_{\alpha\beta} \colon U_\alpha \cap U_\beta \to G$ via $s_\beta(x) = s_\alpha(x)\cdot g_{\alpha\beta}(x)$, obedecendo à identidade de cociclo $g_{\alpha\beta}g_{\beta\gamma} = g_{\alpha\gamma}$. Campos de matéria em uma representação $\rho \colon G \to \mathrm{GL}(V)$ são seções do **fibrado vetorial associado** $E = P \times_\rho V$, representados localmente por funções com valores em $V$, $\psi_\alpha \colon U_\alpha \to V$, coladas por $\psi_\beta = \rho(g_{\alpha\beta})^{-1}\psi_\alpha$ (ou $g\psi$ sob convenções ativas à esquerda).

## Formas de conexão e transformações de gauge não homogêneas

Uma **conexão de Ehresmann** em $P$ é uma um-forma com valores em $\mathfrak{g}$, $\omega \in \Omega^1(P; \mathfrak{g})$, satisfazendo a equivariância $R_g^{*}\omega = \mathrm{Ad}_{g^{-1}}\omega$ e reproduzindo os geradores verticais $\omega(\xi_P) = \xi$. Puxando $\omega$ para o espaço-tempo $U_\alpha$ por meio de uma seção local $s_\alpha$, define-se o **potencial de gauge local** $A_\alpha = s_\alpha^{*}\omega \in \Omega^1(U_\alpha; \mathfrak{g})$ (na notação da física, com acoplamento $g_s$ e geradores hermitianos, $A^{\mathrm{math}} = -i g_s A^{\mathrm{phys}}_\mu dx^\mu$; aqui usamos a convenção matemática anti-hermitiana $D_\mu = \partial_\mu + A_\mu$ para que nenhum fator $i$ espúrio polua as identidades). Sob uma transformação de gauge local $g \colon U \to G$ que envia $s \mapsto s' = s\cdot g$, o potencial de gauge se transforma de forma **não homogênea**:
$$A' = g^{-1} A g + g^{-1} dg.$$
Para $G = \mathrm{U}(1)$ abeliano, com $g = e^{i\chi(x)}$ e $A = -i e A^{\mathrm{EM}}$, isso se reduz diretamente à conhecida mudança de gauge de Maxwell $(A^{\mathrm{EM}})'_\mu = A^{\mathrm{EM}}_\mu - \frac{1}{e}\partial_\mu\chi$!

## Derivadas covariantes e transporte paralelo (linhas de Wilson)

Como as derivadas parciais ordinárias $\partial_\mu(g^{-1}\psi) = g^{-1}\partial_\mu\psi + (\partial_\mu g^{-1})\psi$ produzem um termo indesejado $\partial_\mu g^{-1}$, substituímos $\partial_\mu$ pela **derivada covariante** $D_\mu \psi = \partial_\mu \psi + A_\mu \psi$ (na representação matricial que define $G$). O termo não homogêneo $g^{-1}\partial_\mu g$ em $A'_\mu$ cancela $(\partial_\mu g^{-1})g$ identicamente, garantindo $D'_\mu\psi' = g^{-1}(D_\mu\psi)$! Integrando $D_{\dot{\gamma}}\psi = 0$ ao longo de uma curva no espaço-tempo $\gamma \colon [0, 1] \to M$, obtém-se o **transportador paralelo (linha de Wilson)** $W(\gamma) = \mathcal{P}\exp\!\left(-\int_\gamma A\right) \in G$, cujo traço ao longo de um laço fechado $W(C) = \operatorname{Tr}\mathcal{P}\exp(-\oint_C A)$ é estritamente invariante de gauge!

## Definição

Seja $\pi \colon P \to M$ um fibrado principal $G$ com forma de conexão $\omega \in \Omega^1(P; \mathfrak{g})$ e seção local $s \colon U \to P$. O **potencial de gauge local** é $A = s^{*}\omega = A_\mu dx^\mu \in \Omega^1(U; \mathfrak{g})$. Para um campo de matéria $\psi \colon U \to V$ em uma representação matricial de $G$, a **derivada covariante de gauge** é
$$D_\mu \psi = \partial_\mu \psi + A_\mu \psi.$$
Uma **transformação de gauge local** $g \colon U \to G$ age por $\psi' = g^{-1}\psi$ e $A'_\mu = g^{-1}A_\mu g + g^{-1}\partial_\mu g$ (ou, equivalentemente, $\psi' = g\psi$ e $A'_\mu = g A_\mu g^{-1} - (\partial_\mu g)g^{-1}$).

## Teorema

**Covariância de gauge de $D_\mu$ e identidade de Ricci.** Sob uma transformação de gauge local diferenciável $g \colon U \to G$ com $\psi' = g^{-1}\psi$ e $A'_\mu = g^{-1}A_\mu g + g^{-1}\partial_\mu g$:
1. $(D'_\mu \psi') = g^{-1}(D_\mu \psi)$ para todo campo de matéria diferenciável $\psi$;
2. O comutador das derivadas covariantes é puramente algébrico (de ordem zero em $\psi$):
$$[D_\mu, D_\nu]\psi = F_{\mu\nu}\psi, \qquad F_{\mu\nu} = \partial_\mu A_\nu - \partial_\nu A_\mu + [A_\mu, A_\nu],$$
e $F_{\mu\nu}$ se transforma de forma **homogênea** na representação adjunta: $F'_{\mu\nu} = g^{-1} F_{\mu\nu} g$.

## Demonstração

Para (1), derive $g^{-1}g = I$ para obter $(\partial_\mu g^{-1})g + g^{-1}(\partial_\mu g) = 0$, logo $\partial_\mu g^{-1} = -g^{-1}(\partial_\mu g)g^{-1}$. Agora calcule $D'_\mu\psi'$ diretamente:
$$D'_\mu\psi' = \partial_\mu(g^{-1}\psi) + (g^{-1}A_\mu g + g^{-1}\partial_\mu g)(g^{-1}\psi)$$
$$= (\partial_\mu g^{-1})\psi + g^{-1}(\partial_\mu\psi) + g^{-1}A_\mu\psi + g^{-1}(\partial_\mu g)g^{-1}\psi.$$
Usando $\partial_\mu g^{-1} + g^{-1}(\partial_\mu g)g^{-1} = 0$, o primeiro e o quarto termos se cancelam identicamente, restando
$$D'_\mu\psi' = g^{-1}(\partial_\mu\psi + A_\mu\psi) = g^{-1}(D_\mu\psi).$$

Para (2), expanda $[D_\mu, D_\nu]\psi = (\partial_\mu + A_\mu)(\partial_\nu\psi + A_\nu\psi) - (\mu \leftrightarrow \nu)$:
$$D_\mu D_\nu\psi = \partial_\mu\partial_\nu\psi + (\partial_\mu A_\nu)\psi + A_\nu\partial_\mu\psi + A_\mu\partial_\nu\psi + A_\mu A_\nu\psi.$$
Subtraindo a expressão com $(\mu \leftrightarrow \nu)$, cancelam-se $\partial_\mu\partial_\nu\psi$ e ambos os termos de primeira derivada $A_\nu\partial_\mu\psi + A_\mu\partial_\nu\psi$ identicamente, restando
$$[D_\mu, D_\nu]\psi = \bigl(\partial_\mu A_\nu - \partial_\nu A_\mu + A_\mu A_\nu - A_\nu A_\mu\bigr)\psi = F_{\mu\nu}\psi.$$
Por fim, como $D'_\mu\psi' = g^{-1}D_\mu\psi$, aplicar $D'_\nu$ duas vezes dá $F'_{\mu\nu}\psi' = [D'_\mu, D'_\nu](g^{-1}\psi) = g^{-1}[D_\mu, D_\nu]\psi = g^{-1}F_{\mu\nu}\psi = (g^{-1}F_{\mu\nu}g)\psi'$ para todo $\psi$, provando $F'_{\mu\nu} = g^{-1}F_{\mu\nu}g$.

## Exemplo resolvido

Considere uma teoria de gauge $\mathrm{SU}(2)$ ($\dim \mathfrak{su}(2) = 3$) com base anti-hermitiana $T_a = -\frac{i}{2}\sigma_a$ satisfazendo $[T_a, T_b] = \varepsilon_{abc} T_c$ (de modo que $T_1 T_2 - T_2 T_1 = T_3$). Tome um potencial de gauge não abeliano **constante** (espacialmente uniforme!) $A_1 = 2 T_1$, $A_2 = 3 T_2$ e $A_0 = A_3 = 0$. Embora TODAS as derivadas parciais $\partial_\mu A_\nu = 0$ se anulem identicamente, calcule a intensidade de campo $F_{12}$:
$$F_{12} = \partial_1 A_2 - \partial_2 A_1 + [A_1, A_2] = 0 - 0 + [2T_1, 3T_2] = 6[T_1, T_2] = 6 T_3 \neq 0!$$
Agora considere um potencial **puro de gauge** $A_\mu = g^{-1}\partial_\mu g$ para qualquer $g \colon \mathbb{R}^4 \to \mathrm{SU}(2)$ diferenciável: como $A$ é a transformação de gauge de $A_0 = 0$, a lei homogênea dá imediatamente $F_{\mu\nu} = g^{-1}(0)g = 0$ identicamente!

## Contraexemplo

Se um potencial de gauge for transformado de forma **homogênea** ($A'_\mu = g^{-1}A_\mu g$, omitindo o termo não homogêneo $g^{-1}\partial_\mu g$), então $D'_\mu\psi' = g^{-1}D_\mu\psi + (\partial_\mu g^{-1})\psi$ falha em preservar a covariância de gauge sempre que $g(x)$ não for constante (a simetria de gauge local se degenera em simetria rígida global)! Além disso, enquanto no eletromagnetismo abeliano $\mathrm{U}(1)$ qualquer $A_\mu$ espacialmente constante tem $F_{\mu\nu} = 0$ e é puro de gauge, no caso **não abeliano** $\mathrm{SU}(N)$ ($N \ge 2$) o exemplo resolvido acima ($A_1 = 2T_1, A_2 = 3T_2$) tem $F_{12} = 6T_3 \neq 0$ e NÃO é equivalente por gauge a $A = 0$!

### Erro comum

Os estudantes frequentemente supõem que um fibrado principal $G$ $P \to M$ é globalmente um produto $M \times G$, de modo que um único potencial de gauge diferenciável $A_\mu$ cobre todo o $M$. Em uma variedade base com topologia não trivial, como $S^2$ (monopolo magnético de Dirac) ou $S^4$ (instanton de Yang-Mills), um fibrado principal não trivial não admite **nenhuma seção global**: $A_\mu$ deve ser definido separadamente em cartas $U_N, U_S$ e colado no equador por uma função de transição topologicamente não trivial $g_{NS}$!

## Conceitos relacionados

Esta lição se baseia em conexões de Ehresmann em fibrados principais e no tensor de campo eletromagnético relativístico. Ela fornece a base para a curvatura de Yang-Mills, a ação e as equações de campo.
