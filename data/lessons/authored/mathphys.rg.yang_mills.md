# Curvatura de Yang-Mills, ação e equações de campo

Em 1954, Chen-Ning Yang e Robert Mills generalizaram a eletrodinâmica $\mathrm{U}(1)$ de Maxwell para grupos de gauge não abelianos $G = \mathrm{SU}(N)$, criando a espinha dorsal dinâmica das forças eletrofraca e nuclear forte. Como a 2-forma de curvatura não abeliana $F = dA + A \wedge A$ contém o comutador quadrático $[A_\mu, A_\nu]$, a ação de Yang-Mills $S_{\mathrm{YM}}[A] = -\frac{1}{2g^2}\int \operatorname{Tr}(F \wedge \star F)$ contém autointerações cúbicas e quárticas do campo de gauge! Diferentemente dos fótons eletricamente neutros que se atravessam linearmente, os glúons não abelianos carregam carga de cor e interagem não linearmente consigo mesmos, obedecendo às equações covariantes de Yang-Mills $D_\mu F^{\mu\nu} = J^\nu$ juntamente com a identidade de Bianchi geométrica $D_\mu \tilde{F}^{\mu\nu} = 0$.

## 2-forma de curvatura e a identidade de Bianchi

Para um potencial de gauge local com valores em $\mathfrak{g}$, $A = A_\mu dx^\mu$, em um espaço-tempo 4D orientado $(M, g)$ com estrela de Hodge $\star$, a **2-forma de curvatura** é $F = dA + A \wedge A = \frac{1}{2}F_{\mu\nu}dx^\mu \wedge dx^\nu$, onde $F_{\mu\nu} = \partial_\mu A_\nu - \partial_\nu A_\mu + [A_\mu, A_\nu]$. Tomando a derivada covariante exterior $d_A \eta = d\eta + [A \wedge \eta]$ de $F$ obtém-se a **identidade de Bianchi** $d_A F = 0$ (equivalentemente $D_\lambda F_{\mu\nu} + D_\mu F_{\nu\lambda} + D_\nu F_{\lambda\mu} = 0$ ou $D_\mu(\star F)^{\mu\nu} = 0$), que generaliza as equações homogêneas de Maxwell $\nabla\cdot\mathbf{B} = 0$ e $\nabla\times\mathbf{E} + \partial_t\mathbf{B} = 0$ para grupos de Lie não abelianos arbitrários!

## Ação de Yang-Mills e escalonamento em dimensão d

Escolha um produto interno $\mathrm{Ad}$-invariante definido negativo em uma álgebra de Lie compacta $\mathfrak{g}$ (para $\mathfrak{su}(N)$ com matrizes anti-hermitianas $T_a$ normalizadas por $\operatorname{Tr}(T_a T_b) = -\frac{1}{2}\delta_{ab}$, ou geradores físicos hermitianos $t_a$ com $\operatorname{Tr}(t_a t_b) = \frac{1}{2}\delta_{ab}$). No espaço euclidiano $\mathbb{R}^d$ (ou de Minkowski $\mathbb{R}^{1, d-1}$ com sinal apropriado), a **ação de Yang-Mills** é
$$S_{\mathrm{YM}}[A] = -\frac{1}{2g^2}\int_M \operatorname{Tr}(F \wedge \star F) = \frac{1}{4g^2}\int_M F_{\mu\nu}^a F^{a\mu\nu}\sqrt{|g|}\,d^d x.$$
Como $F_{\mu\nu}$ escala como $L^{-2}$ e $d^d x$ escala como $L^d$, sob uma dilatação espacial $x \mapsto \lambda x$ ($A_\mu(x) \mapsto \lambda A_\mu(\lambda x)$) a ação escala como $S_{\mathrm{YM}} \mapsto \lambda^{4 - d} S_{\mathrm{YM}}$! Em **$d = 4$ dimensões** — e SOMENTE em $d = 4$ — a ação de Yang-Mills é **conformemente invariante** ($\lambda^0 = 1$) e a constante de acoplamento $g$ é adimensional!

## Equações de campo não lineares de Yang-Mills e conservação covariante da corrente

Variando $S_{\mathrm{YM}}[A]$ em relação a $A \to A + \delta A$ obtém-se $\delta F = d_A(\delta A)$, e integrando por partes produz-se as **equações de campo de Yang-Mills**:
$$d_A(\star F) = 0 \quad (\text{no vácuo}), \qquad D_\mu F^{\mu\nu} = \partial_\mu F^{\mu\nu} + [A_\mu, F^{\mu\nu}] = J^\nu \quad (\text{com fonte }J^\nu).$$
Como $D_\nu D_\mu F^{\mu\nu} = \frac{1}{2}[D_\nu, D_\mu]F^{\mu\nu} = \frac{1}{2}[F_{\nu\mu}, F^{\mu\nu}] = 0$ identicamente por antissimetria, as equações de Yang-Mills impõem automaticamente a **conservação covariante da corrente** $D_\nu J^\nu = 0$ (substituindo a conservação ordinária de Maxwell $\partial_\nu J^\nu = 0$).

## Definição

Seja $P \to (M^d, g)$ um fibrado principal $G$ com grupo de estrutura compacto $G$ e conexão $A \in \Omega^1(U; \mathfrak{g})$ (geradores anti-hermitianos $\operatorname{Tr}(T_a T_b) = -\frac{1}{2}\delta_{ab}$). Sua **2-forma de curvatura** é $F = dA + A \wedge A$. Em uma $d$-variedade riemanniana (assinatura euclidiana), o **funcional de Yang-Mills** é
$$S_{\mathrm{YM}}[A] = \frac{1}{4g^2}\int_M F_{\mu\nu}^a F^{a\mu\nu}\sqrt{g}\,d^d x = -\frac{1}{2g^2}\int_M \operatorname{Tr}(F \wedge \star F).$$
Uma conexão $A$ é uma **conexão de Yang-Mills** se for um ponto crítico de $S_{\mathrm{YM}}$, resolvendo $d_A(\star F) = 0$.

## Teorema

**Equações de Euler-Lagrange de Yang-Mills e identidade de Bianchi.** Seja $A$ uma conexão suave em um fibrado principal $G$ sobre uma $d$-variedade riemanniana (ou lorentziana) compacta orientada $(M, g)$ sem fronteira (ou com variação nula em $\partial M$).
1. **Identidade de Bianchi**: $d_A F = dF + [A \wedge F] = 0$ vale identicamente para toda conexão $A$.
2. **Equação de Euler-Lagrange**: $A$ é um ponto estacionário de $S_{\mathrm{YM}}[A]$ se e somente se $d_A(\star F) = 0$ (em componentes, $D_\mu F^{\mu\nu} = 0$).
3. **Invariância conforme em $d = 4$**: Em uma 4-variedade, substituir $g$ por $\tilde{g} = \Omega^2 g$ ($\Omega > 0$) deixa $S_{\mathrm{YM}}[A]$ e as equações de Yang-Mills estritamente invariantes.

## Demonstração

Para (1), calcule $dF = d(dA + A \wedge A) = 0 + dA \wedge A - A \wedge dA$ (já que $A$ é uma 1-forma). Enquanto isso, $[A \wedge F] = A \wedge F - F \wedge A$ (para formas com valores na álgebra de Lie de graus 1 e 2). Substitua $F = dA + A \wedge A$:
$$d_A F = (dA \wedge A - A \wedge dA) + A \wedge (dA + A \wedge A) - (dA + A \wedge A)\wedge A = A \wedge A \wedge A - A \wedge A \wedge A = 0.$$
Portanto $d_A F = 0$ identicamente!

Para (2), varie $A_\epsilon = A + \epsilon \eta$ para qualquer $\eta \in \Omega^1(M; \mathrm{ad}\,P)$ de suporte compacto. A curvatura se expande como
$$F(A + \epsilon\eta) = d(A + \epsilon\eta) + (A + \epsilon\eta)\wedge(A + \epsilon\eta) = F + \epsilon(d\eta + A \wedge \eta + \eta \wedge A) + O(\epsilon^2) = F + \epsilon\,d_A\eta + O(\epsilon^2).$$
Usando a simetria do produto interno $\int \operatorname{Tr}(\alpha \wedge \star \beta) = \int \operatorname{Tr}(\beta \wedge \star \alpha)$ e a $\mathrm{Ad}$-invariância $\operatorname{Tr}([A \wedge \eta]\wedge \star F) = -\operatorname{Tr}(\eta \wedge [A \wedge \star F])$:
$$\left.\frac{d}{d\epsilon}\right|_{\epsilon=0} S_{\mathrm{YM}}[A + \epsilon\eta] = -\frac{1}{g^2}\int_M \operatorname{Tr}\bigl((d_A\eta) \wedge \star F\bigr) = -\frac{1}{g^2}\int_M d\operatorname{Tr}(\eta \wedge \star F) + \frac{1}{g^2}\int_M \operatorname{Tr}\bigl(\eta \wedge d_A(\star F)\bigr).$$
A derivada total se anula pelo teorema de Stokes. Como $\eta$ é arbitrário e $-\operatorname{Tr}$ é definido positivo, $\delta S_{\mathrm{YM}} = 0$ vale se e somente se $d_A(\star F) = 0$.

Para (3), em uma $d$-variedade a estrela de Hodge em $p$-formas escala sob $\tilde{g} = \Omega^2 g$ como $\tilde{\star}\alpha = \Omega^{d - 2p}\star\alpha$. Para a 2-forma de curvatura ($p = 2$), $\tilde{\star}F = \Omega^{d - 4}\star F$. Quando $d = 4$, $\Omega^{4 - 4} = 1$, então $\tilde{\star}F = \star F$ identicamente, deixando tanto $S_{\mathrm{YM}}$ quanto $d_A(\star F) = 0$ conformemente invariantes!

## Exemplo resolvido

Considere um campo de gauge $\mathrm{SU}(2)$ no espaço euclidiano $\mathbb{R}^4$ com acoplamento $g = 2$ e componentes de intensidade de campo constantes e uniformes $F_{12}^3 = 4$, $F_{34}^3 = 3$ (todos os demais $F_{\mu\nu}^a = 0$ para $\mu < \nu$). Lembrando que a soma $F_{\mu\nu}^a F^{a\mu\nu}$ percorre TODOS os pares ordenados $(\mu, \nu)$, cada par não ordenado $\mu < \nu$ entra duas vezes:
$$F_{\mu\nu}^a F^{a\mu\nu} = 2\bigl((F_{12}^3)^2 + (F_{34}^3)^2\bigr) = 2(16 + 9) = 50.$$
Assim, a densidade de ação de Yang-Mills euclidiana é
$$\mathcal{L}_{\mathrm{YM}} = \frac{1}{4g^2}F_{\mu\nu}^a F^{a\mu\nu} = \frac{50}{4(4)} = \frac{50}{16} = 3{,}125.$$
Sobre uma caixa quadridimensional de volume $V_4 = 8$, a ação total é $S_{\mathrm{YM}} = 3{,}125 \times 8 = 25$.

## Contraexemplo

Em qualquer dimensão $d \neq 4$, o funcional de Yang-Mills **NÃO é conformemente invariante** e o **teorema de escalonamento de Derrick** proíbe soluções de Yang-Mills estáticas/euclidianas não triviais de ação finita em $\mathbb{R}^d$! Sob $A_\lambda(x) = \lambda A(\lambda x)$, $S_{\mathrm{YM}}[A_\lambda] = \lambda^{4-d} S_{\mathrm{YM}}[A]$. Derivando em $\lambda = 1$ obtém-se $\left.\frac{d}{d\lambda}\right|_{\lambda=1} S_{\mathrm{YM}}[A_\lambda] = (4 - d)S_{\mathrm{YM}}[A] = 0$ para qualquer ponto crítico de ação finita! Quando $d \neq 4$, isso força $S_{\mathrm{YM}}[A] = 0$, logo $F \equiv 0$ (gauge puro)! Somente na dimensão crítica $d = 4$ (onde $4 - d = 0$) podem existir instantons de Yang-Mills não triviais de ação finita!

### Erro comum

Os estudantes frequentemente esquecem o fator de 2 entre somar sobre todos os pares de índices ordenados $\sum_{\mu, \nu} F_{\mu\nu}^a F^{a\mu\nu}$ e pares não ordenados $\sum_{\mu < \nu} (F_{\mu\nu}^a)^2$, escrevendo $\frac{1}{4g^2}\sum_{\mu < \nu} (F_{\mu\nu}^a)^2$ em vez de $\frac{1}{2g^2}\sum_{\mu < \nu}(F_{\mu\nu}^a)^2$. Como $F_{\mu\nu} = -F_{\nu\mu}$, cada componente de campo independente ($\mathbf{E}^a$ e $\mathbf{B}^a$) aparece duas vezes em $\frac{1}{4}F_{\mu\nu}^a F^{a\mu\nu} = \frac{1}{2}(|\mathbf{B}^a|^2 - |\mathbf{E}^a|^2)$ no espaço de Minkowski (ou $+\frac{1}{2}(|\mathbf{B}^a|^2 + |\mathbf{E}^a|^2)$ no espaço euclidiano).

## Conceitos relacionados

Esta aula se baseia em Fibrados principais, potenciais de gauge e derivadas covariantes, Formas de curvatura em fibrados e Equações covariantes de Maxwell e invariantes de campo. Ela fornece a base para Campos de Yang-Mills autoduais e instantons BPST.
