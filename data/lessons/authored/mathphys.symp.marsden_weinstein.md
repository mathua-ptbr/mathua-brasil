# Redução simplética de Marsden-Weinstein

Quando um sistema hamiltoniano possui um grupo de simetria contínuo $G$ com um mapa momento equivariante $\mu \colon M \to \mathfrak{g}^{*}$, restringir a um conjunto de nível $\mu^{-1}(\nu)$ elimina $\dim G$ variáveis por meio das leis de conservação, mas a restrição de $\omega$ a $\mu^{-1}(\nu)$ torna-se degenerada ao longo das direções das órbitas de simetria. A redução de Marsden-Weinstein quocienta exatamente essas direções degeneradas — as órbitas do estabilizador coadjunto $G_\nu$ — produzindo um espaço de fase reduzido $M_\nu = \mu^{-1}(\nu)/G_\nu$ menor e estritamente simplético. Toda redução clássica de simetria em mecânica, desde a eliminação de coordenadas cíclicas até a redução do movimento sob força central à dinâmica radial e a construção do espaço projetivo complexo $\mathbb{CP}^{n-1}$ a partir de $\mathbb{C}^n$, é uma instância deste teorema.

## Conjuntos de nível, subgrupos de isotropia e contagem de dimensões

Fixe um valor $\nu \in \mathfrak{g}^{*}$ e seja $G_\nu = \{g \in G : \mathrm{Ad}^{*}_g \nu = \nu\}$ o seu subgrupo de isotropia coadjunto, com álgebra de Lie $\mathfrak{g}_\nu$. Como $\mu$ é equivariante, $G_\nu$ é o subgrupo maximal de $G$ que preserva o conjunto de nível $\mu^{-1}(\nu)$. Quando $\nu$ é um valor regular de $\mu$, $\mu^{-1}(\nu)$ tem dimensão $\dim M - \dim G$. Se $G_\nu$ age de forma livre e própria sobre $\mu^{-1}(\nu)$, o quociente $M_\nu = \mu^{-1}(\nu)/G_\nu$ é uma variedade suave de dimensão
$$\dim M_\nu = \dim M - \dim G - \dim G_\nu.$$
Quando $G$ é abeliano (como $S^1$ ou $T^k$), $G_\nu = G$, logo $\dim M_\nu = \dim M - 2\dim G$: cada simetria abeliana remove duas dimensões do espaço de fase (uma coordenada cíclica e um momento conjugado conservado).

## Núcleo da forma de área restrita

Por que o quociente por $G_\nu$ restaura a não degenerescência? Em qualquer $x \in \mu^{-1}(\nu)$, o espaço tangente $T_x(\mu^{-1}(\nu)) = \ker(d\mu_x)$ é igual ao complemento ortogonal simplético $(T_x(G \cdot x))^{\omega}$ da órbita completa de $G$. Portanto, o espaço nulo (radical) da forma de área puxada $i^{*}\omega$ sobre $\mu^{-1}(\nu)$ é
$$\ker(i^{*}\omega_x) = T_x(\mu^{-1}(\nu)) \cap (T_x(\mu^{-1}(\nu)))^{\omega} = T_x(\mu^{-1}(\nu)) \cap T_x(G \cdot x) = T_x(G_\nu \cdot x).$$
As direções degeneradas de $i^{*}\omega$ coincidem precisamente com os espaços tangentes às órbitas de $G_\nu$, de modo que passar ao quociente $\pi \colon \mu^{-1}(\nu) \to M_\nu$ aniquila todo o núcleo e produz uma única forma de área fechada não degenerada $\omega_\nu$.

## Dinâmica hamiltoniana reduzida

Qualquer hamiltoniana $G$-invariante $H \in C^{\infty}(M)$ restringe-se a uma função $G_\nu$-invariante sobre $\mu^{-1}(\nu)$ e, portanto, desce para uma única hamiltoniana reduzida $H_\nu \in C^{\infty}(M_\nu)$ satisfazendo $H_\nu \circ \pi = H \circ i$. As curvas integrais de $X_H$ dentro de $\mu^{-1}(\nu)$ projetam-se diretamente nas curvas integrais do campo vetorial hamiltoniano reduzido $X_{H_\nu}$ sobre $(M_\nu, \omega_\nu)$.

## Definição

Seja $\Psi \colon G \times M \to M$ uma ação hamiltoniana sobre $(M, \omega)$ com mapa momento equivariante $\mu \colon M \to \mathfrak{g}^{*}$. Para $\nu \in \mathfrak{g}^{*}$ com grupo de isotropia coadjunto $G_\nu = \{g \in G : \mathrm{Ad}^{*}_g \nu = \nu\}$, suponha que $\nu$ é um valor regular de $\mu$ e que $G_\nu$ age de forma livre e própria sobre $\mu^{-1}(\nu)$. A variedade quociente $M_\nu = \mu^{-1}(\nu)/G_\nu$ com projeção $\pi \colon \mu^{-1}(\nu) \to M_\nu$ e inclusão $i \colon \mu^{-1}(\nu) \hookrightarrow M$ é chamada de **quociente simplético de Marsden-Weinstein** (ou **espaço de fase reduzido**), frequentemente denotada por $M //_\nu G$.

## Teorema

**Teorema de Marsden-Weinstein-Meyer.** Sob as hipóteses acima, existe uma única forma de área simplética $\omega_\nu$ sobre $M_\nu = \mu^{-1}(\nu)/G_\nu$ tal que
$$\pi^{*}\omega_\nu = i^{*}\omega.$$
Sua dimensão é $\dim M_\nu = \dim M - \dim G - \dim G_\nu$ (que é sempre par). Além disso, toda hamiltoniana $G$-invariante $H$ desce para $H_\nu \in C^{\infty}(M_\nu)$ cujo fluxo é a $\pi$-projeção do fluxo de $X_H$ sobre $\mu^{-1}(\nu)$.

## Demonstração

Como $G_\nu$ age de forma livre e própria sobre a subvariedade mergulhada $Z = \mu^{-1}(\nu)$, o quociente $\pi \colon Z \to M_\nu$ é um fibrado principal de grupo $G_\nu$. Primeiro, determine o núcleo de $i^{*}\omega$ em $x \in Z$. Um vetor $v \in T_x M$ pertence a $T_x Z = \ker(d\mu_x)$ se e somente se $d\mu^\xi(v) = 0$ para todo $\xi \in \mathfrak{g}$, o que, por $\iota_{\xi_M}\omega = d\mu^\xi$, significa $\omega_x(\xi_M(x), v) = 0$ para todo $\xi \in \mathfrak{g}$. Assim, $T_x Z = (T_x(G \cdot x))^{\omega}$. Tomando complementos simpléticos, obtém-se $(T_x Z)^{\omega} = T_x(G \cdot x)$.

Em seguida, um vetor $\xi_M(x) \in T_x(G \cdot x)$ pertence a $T_x Z = \ker(d\mu_x)$ se e somente se $0 = d\mu_x(\xi_M(x)) = \left.\frac{d}{dt}\right|_{t=0} \mathrm{Ad}^{*}_{\exp(t\xi)}\nu = \mathrm{ad}^{*}_\xi \nu$ (usando a equivariância de $\mu$), o que vale precisamente quando $\xi \in \mathfrak{g}_\nu$. Logo,
$$\ker(i^{*}\omega_x) = T_x Z \cap (T_x Z)^{\omega} = T_x Z \cap T_x(G \cdot x) = T_x(G_\nu \cdot x) = \ker(d\pi_x).$$
Como $i^{*}\omega$ é $G_\nu$-invariante e se anula sobre os vetores verticais $\ker(d\pi)$, ela desce para uma única forma de área suave $\omega_\nu$ sobre $M_\nu$ satisfazendo $\pi^{*}\omega_\nu = i^{*}\omega$. A não degenerescência segue diretamente porque $\ker(i^{*}\omega_x) = \ker(d\pi_x)$: se $\omega_\nu(d\pi(u), d\pi(v)) = 0$ para todo $v \in T_x Z$, então $u \in \ker(d\pi_x)$, logo $d\pi(u) = 0$. Por fim, $\pi^{*}(d\omega_\nu) = d(\pi^{*}\omega_\nu) = d(i^{*}\omega) = i^{*}(d\omega) = 0$; a sobrejetividade de $d\pi$ implica $d\omega_\nu = 0$.

## Exemplo resolvido

Considere $M = \mathbb{C}^n \cong \mathbb{R}^{2n}$ com $\omega = \sum_{j=1}^n dq^j \wedge dp_j = \frac{i}{2}\sum_{j=1}^n dz^j \wedge d\bar{z}^j$ e a ação diagonal de $G = S^1$ dada por $e^{i\theta} \cdot z = e^{i\theta} z$. Seu mapa momento equivariante é $\mu(z) = -\frac{1}{2}|z|^2$ (ou $+\frac{1}{2}|z|^2$ com a convenção de sinal oposta). Para qualquer valor regular $\nu = -\frac{r^2}{2} < 0$, o conjunto de nível $\mu^{-1}(\nu)$ é a esfera $(2n-1)$-dimensional $S^{2n-1}(r)$ de raio $r$. Como $S^1$ é abeliano, $G_\nu = S^1$ age de forma livre sobre $S^{2n-1}(r)$, produzindo a variedade simplética reduzida
$$M_\nu = S^{2n-1}(r)/S^1 = \mathbb{CP}^{n-1}$$
equipada com um múltiplo da forma simplética de Fubini-Study. Para $n = 4$ ($\dim M = 8$, $\dim G = \dim G_\nu = 1$), $\dim M_\nu = 8 - 1 - 1 = 6$, o que coincide com $\dim_{\mathbb{R}} \mathbb{CP}^3 = 6$. Para $G = \mathrm{SO}(3)$ não abeliano agindo sobre $T^{*}\mathbb{R}^3$ ($\dim M = 6$, $\dim G = 3$) com momento angular não nulo $\nu \neq 0$, o estabilizador é formado pelas rotações em torno de $\nu$, de modo que $G_\nu \cong \mathrm{SO}(2)$ tem $\dim G_\nu = 1$, resultando em $\dim M_\nu = 6 - 3 - 1 = 2$ (posição radial e momento radial).

## Contraexemplo

Se a ação de $G_\nu$ sobre $\mu^{-1}(\nu)$ não for livre, o quociente $M_\nu$ desenvolve singularidades orbifold ou cônicas e deixa de ser uma variedade simplética suave. Sobre $M = \mathbb{C}^2$ com $S^1$ agindo por pesos $(1, 2)$, isto é, $e^{i\theta}\cdot(z_1, z_2) = (e^{i\theta} z_1, e^{2i\theta} z_2)$ e $\mu(z_1, z_2) = \frac{1}{2}(|z_1|^2 + 2|z_2|^2)$, o valor $\nu = 1$ é regular, mas o ponto $(0, 1/\sqrt{2}) \in \mu^{-1}(1)$ tem estabilizador não trivial $\mathbb{Z}_2 = \{\pm 1\} \subset S^1$. Assim, $\mu^{-1}(1)/S^1$ é o espaço projetivo ponderado $\mathbb{CP}(1, 2)$, um orbifold simplético com um ponto cônico $\mathbb{Z}_2$ em vez de uma variedade suave. Em $\nu = 0$ (que não é valor regular), $\mu^{-1}(0) = \{0\}$ colapsa a um ponto.

### Erro comum

Um erro comum ao calcular a dimensão reduzida para um grupo de simetria não abeliano $G$ é escrever $\dim M - 2\dim G$ em vez de $\dim M - \dim G - \dim G_\nu$. Para uma partícula livre ou o problema de Kepler em $\mathbb{R}^3$ com $G = \mathrm{SO}(3)$ ($\dim G = 3$), escrever $6 - 2(3) = 0$ preveria falsamente um espaço de fase reduzido de dimensão zero; como um vetor de momento angular não nulo $\nu \neq 0$ tem estabilizador $G_\nu = \mathrm{SO}(2)$ ($\dim G_\nu = 1$), o verdadeiro espaço de fase reduzido tem dimensão $6 - 3 - 1 = 2$.

## Conceitos relacionados

Esta aula baseia-se em ações hamiltonianas de grupo e mapas momento equivariantes e em fibrados principais de grupo $G$. Ela serve como modelo para a redução de gauge na teoria de Yang-Mills e para a redução do fibrado cotangente em mecânica.
