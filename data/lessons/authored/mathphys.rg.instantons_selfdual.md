# Campos de Yang-Mills autoduais e instantons BPST

As equações de campo de Yang-Mills $d_A(\star F) = 0$ são um sistema assustador de EDPs não lineares de segunda ordem acopladas. No entanto, no espaço-tempo euclidiano quadridimensional, Belavin, Polyakov, Schwartz e Tyupkin (BPST, 1975) descobriram um milagre geométrico: completar o quadrado dentro da ação de Yang-Mills decompõe $S_{\mathrm{YM}}[A]$ em uma integral estritamente não negativa de $|F \mp \star F|^2$ mais um **invariante topológico** — o segundo número de Chern $k \in \mathbb{Z}$! Consequentemente, qualquer conexão que resolva a equação de autodualidade de **primeira ordem** $\star F = \pm F$ automaticamente resolve as equações completas de Yang-Mills de segunda ordem e atinge o **mínimo absoluto** exato da ação $S_{\mathrm{YM}} = \frac{8\pi^2 |k|}{g^2}$ em seu setor topológico!

## Dualidade de Hodge no espaço euclidiano 4D e a cota de Bogomolny

Em uma variedade riemanniana 4D orientada (como $\mathbb{R}^4$ ou $S^4$), o operador estrela de Hodge $\star \colon \Omega^2 \to \Omega^2$ satisfaz $\star^2 = +1$, decompondo ortogonalmente toda 2-forma de curvatura em parte autodual ($F_+ = \frac{1}{2}(F + \star F)$ com $\star F_+ = +F_+$) e antiautodual ($F_- = \frac{1}{2}(F - \star F)$ com $\star F_- = -F_-$). Expandir a integral não negativa $-\frac{1}{2g^2}\int \operatorname{Tr}((F \mp \star F) \wedge \star(F \mp \star F)) \ge 0$ fornece a **cota topológica inferior de Bogomolny**:
$$S_{\mathrm{YM}}[A] = -\frac{1}{2g^2}\int \operatorname{Tr}(F \wedge \star F) \ge \frac{1}{2g^2}\left|\int \operatorname{Tr}(F \wedge F)\right| = \frac{8\pi^2 |k|}{g^2},$$
onde $k = -\frac{1}{8\pi^2}\int \operatorname{Tr}(F \wedge F) \in \mathbb{Z}$ é o **número de instantons** (número de Pontryagin / segundo número de Chern, com $\operatorname{Tr}(T_a T_b) = -\frac{1}{2}\delta_{ab}$). A igualdade vale se e somente se $\star F = +F$ ($k > 0$, **instanton**) ou $\star F = -F$ ($k < 0$, **anti-instanton**).

## Por que a autodualidade implica as equações completas de Yang-Mills

Sempre que $\star F = \pm F$, substituindo diretamente na identidade de Bianchi automática $d_A F = 0$ obtemos
$$d_A(\star F) = \pm d_A F = 0!$$
Assim, toda solução da EDP de autodualidade de primeira ordem automaticamente resolve a equação de Yang-Mills de segunda ordem e minimiza a ação dentro de sua classe de homotopia. Fisicamente, os instantons euclidianos descrevem eventos de tunelamento quântico não perturbativos entre vácuos de calibre topologicamente distintos, ponderados pela amplitude de tunelamento $e^{-S_{\mathrm{YM}}} = e^{-8\pi^2 |k|/g^2}$ (invisível a todas as ordens da teoria de perturbação, pois $e^{-c/g^2}$ tem série de Taylor identicamente nula em $g = 0$!).

## Instanton BPST explícito e dimensão do espaço de módulos

Para $G = \mathrm{SU}(2)$ em $\mathbb{R}^4$, o **instanton BPST** explícito com $k = 1$ centrado em $x_0 \in \mathbb{R}^4$ com tamanho de escala arbitrário $\rho > 0$ tem potencial $A_\mu(x) = \frac{|x - x_0|^2}{|x - x_0|^2 + \rho^2} g(x)^{-1}\partial_\mu g(x)$ (onde $g(x) = \frac{(x_4 - x_{0,4})I + i(\mathbf{x} - \mathbf{x}_0)\cdot\boldsymbol{\sigma}}{|x - x_0|} \in \mathrm{SU}(2)$ dá uma volta em torno de $S^3_\infty \to \mathrm{SU}(2) \cong S^3$, realizando $\pi_3(\mathrm{SU}(2)) \cong \mathbb{Z}$). Sua densidade de curvatura atinge o pico em $x_0$ como $\frac{192\rho^4}{(|x - x_0|^2 + \rho^2)^4}$ e integra-se exatamente para $S_{\mathrm{YM}} = \frac{8\pi^2}{g^2}$ independentemente de $\rho$ (pela invariância conforme 4D!). Pelo teorema do índice de Atiyah-Hitchin-Singer, o espaço de módulos dos instantons $\mathrm{SU}(2)$ de carga $k$ em $S^4$ (módulo transformações de calibre enquadradas) tem dimensão $8k - 3$ (para $k = 1$: 4 coordenadas de posição $x_0$ mais 1 tamanho de escala $\rho$, totalizando 5!).

## Definição

Seja $A$ uma conexão de ação finita em um fibrado principal $\mathrm{SU}(N)$ sobre o espaço euclidiano $\mathbb{R}^4$ (estendendo-se por Uhlenbeck a $S^4$) com curvatura anti-hermitiana $F = \frac{1}{2}F_{\mu\nu}dx^\mu \wedge dx^\nu$ e $\operatorname{Tr}(T_a T_b) = -\frac{1}{2}\delta_{ab}$. A **carga topológica** (**número de instantons**) é
$$k = -\frac{1}{8\pi^2}\int_{\mathbb{R}^4} \operatorname{Tr}(F \wedge F) = \frac{1}{32\pi^2}\int_{\mathbb{R}^4} F_{\mu\nu}^a (\star F)^{a\mu\nu}\,d^4 x \in \mathbb{Z}.$$
A conexão $A$ é **autodual** (um **instanton**) se $\star F = +F$ e **antiautodual** (um **anti-instanton**) se $\star F = -F$.

## Teorema

**Cota de Bogomolny para Yang-Mills euclidiano 4D.** Para toda conexão $\mathrm{SU}(N)$ suave de ação finita $A$ em $\mathbb{R}^4$ com número de instantons $k \in \mathbb{Z}$,
$$S_{\mathrm{YM}}[A] \ge \frac{8\pi^2 |k|}{g^2},$$
com igualdade se e somente se $A$ é autodual ($\star F = +F$, quando $k \ge 0$) ou antiautodual ($\star F = -F$, quando $k \le 0$). Além disso, toda conexão (anti)autodual satisfaz automaticamente a equação de Yang-Mills $d_A(\star F) = 0$.

## Demonstração

Como o produto interno euclidiano $-\operatorname{Tr}(\alpha \wedge \star\alpha)$ em 2-formas com valores em $\mathfrak{su}(N)$ é estritamente positivo definido, temos para qualquer escolha de sinal $\pm$:
$$0 \le -\frac{1}{2g^2}\int_{\mathbb{R}^4} \operatorname{Tr}\bigl((F \mp \star F) \wedge \star(F \mp \star F)\bigr).$$
Expanda o integrando usando $\star^2 = +1$ em 2-formas no espaço euclidiano 4D e $\operatorname{Tr}(\star F \wedge F) = \operatorname{Tr}(F \wedge \star F)$ (já que 2-formas comutam sob $\wedge$ e o traço é cíclico):
$$(F \mp \star F) \wedge \star(F \mp \star F) = F \wedge \star F + (\star F) \wedge F \mp 2 F \wedge F = 2(F \wedge \star F) \mp 2(F \wedge F).$$
Substituindo na desigualdade obtemos
$$0 \le -\frac{1}{g^2}\int_{\mathbb{R}^4} \operatorname{Tr}(F \wedge \star F) \pm \frac{1}{g^2}\int_{\mathbb{R}^4} \operatorname{Tr}(F \wedge F) = 2 S_{\mathrm{YM}}[A] \mp \frac{16\pi^2 k}{g^2}.$$
Dividindo por 2 obtemos AMBAS $S_{\mathrm{YM}}[A] \ge +\frac{8\pi^2 k}{g^2}$ e $S_{\mathrm{YM}}[A] \ge -\frac{8\pi^2 k}{g^2}$, logo $S_{\mathrm{YM}}[A] \ge \frac{8\pi^2 |k|}{g^2}$! A igualdade ocorre se e somente se $F \mp \star F = 0$ identicamente, isto é, $\star F = \pm F$. Por fim, sempre que $\star F = \pm F$, a identidade de Bianchi $d_A F = 0$ fornece imediatamente $d_A(\star F) = \pm d_A F = 0$.

## Exemplo resolvido

Calcule a ação exata do instanton BPST, a dimensão do espaço de módulos e a relação de campo autodual para um instanton $\mathrm{SU}(2)$ de carga topológica $k = 3$ com acoplamento de calibre $g = 2$:
- Ação euclidiana mínima:
$$S_{\mathrm{YM}} = \frac{8\pi^2 |k|}{g^2} = \frac{8\pi^2 (3)}{4} = 6\pi^2 \approx 59,22.$$
- Dimensão do espaço de módulos de instantons $\mathrm{SU}(2)$ não enquadrados em $S^4$ (para $k \ge 1$): $\dim \mathcal{M}_k = 8k - 3 = 8(3) - 3 = 21$ (e para $\mathrm{SU}(N)$ geral: $4Nk - N^2 + 1$ para $k$ suficientemente grande, ou $4Nk$ enquadrado!).
- Verificando $\star F = +F$ em componentes ($\varepsilon_{1234} = +1$): $F_{12}^a = F_{34}^a$, $F_{13}^a = -F_{24}^a$ e $F_{14}^a = F_{23}^a$, isto é, os campos elétrico e magnético euclidianos são iguais ($\mathbf{E}^a = \mathbf{B}^a$)!

## Contraexemplo

Instantons autoduais com valores reais existem SOMENTE na **assinatura euclidiana** $(+, +, +, +)$ e SOMENTE para fibrados **não abelianos** (ou sobre variedades compactas)! Na **assinatura de Minkowski** $(-, +, +, +)$, o operador estrela de Hodge em 2-formas satisfaz $\star^2 = -1$ (NÃO $+1$!), então seus autovalores são $\pm i$! Consequentemente, $\star F = \pm F$ NÃO tem soluções reais não nulas no espaço-tempo de Minkowski ($F = \star^2 F = -F \implies F = 0$): instantons são estritamente configurações de tunelamento euclidianas! Além disso, para $G = \mathrm{U}(1)$ abeliano em $\mathbb{R}^4$, $\pi_3(\mathrm{U}(1)) = 0$, então NÃO existem instantons $\mathrm{U}(1)$ não triviais de ação finita em $\mathbb{R}^4$!

### Erro comum

Estudantes frequentemente supõem que toda solução de ação finita das equações de Yang-Mills euclidianas 4D $d_A(\star F) = 0$ deve ser autodual ou antiautodual. Embora todo **mínimo local** em $k = \pm 1$ seja (anti)autodual, Sibner, Sibner e Uhlenbeck (1989) provaram que existem soluções de **ponto de sela** não minimais de $d_A(\star F) = 0$ em $S^4$ (mesmo no setor $k = 0$!) que não satisfazem nem $\star F = +F$ nem $\star F = -F$.

## Conceitos relacionados

Esta aula baseia-se em curvatura, ação e equações de campo de Yang-Mills e em classes de Chern e teoria de Chern-Weil. Ela fornece a base para formas de Chern-Simons, monopolos e invariantes topológicos.
