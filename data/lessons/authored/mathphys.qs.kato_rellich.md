# Limitação relativa e o teorema de Kato-Rellich

Provar diretamente que um hamiltoniano atômico ou molecular $H = -\Delta + V(x)$ é autoadjunto é desafiador quando o potencial de Coulomb $V(x) = -Z/|x|$ diverge no núcleo. O teorema de Kato-Rellich resolve isso de forma perturbativa: se uma perturbação simétrica $V$ é controlada por um operador base autoadjunto conhecido $A$ com limite relativo $a < 1$, então $A + V$ permanece autoadjunto no mesmo domínio exato $\mathcal{D}(A)$ sem adquirir condições de contorno extras. A aplicação marcante de Kato em 1951 desse teorema provou a autoadjunção fundamental de todos os hamiltonianos atômicos e moleculares não relativísticos.

## Perturbações limitadas por operador e limites relativos

Seja $A$ um operador autoadjunto em $\mathcal{H}$. Um operador linear $B$ é **$A$-limitado** se $\mathcal{D}(A) \subset \mathcal{D}(B)$ e existem constantes não negativas $a, b \ge 0$ tais que
$$\|B\psi\| \le a\|A\psi\| + b\|\psi\| \qquad \text{para todo }\psi \in \mathcal{D}(A).$$
O ínfimo $a_0$ de todos os $a$ admissíveis é chamado de **$A$-limite** de $B$. Sempre que $a_0 = 0$, $B$ é chamado de **infinitesimalmente $A$-limitado** (para todo $\varepsilon > 0$ existe $b_\varepsilon$ com $\|B\psi\| \le \varepsilon\|A\psi\| + b_\varepsilon\|\psi\|$). Operadores limitados sempre têm $A$-limite $a_0 = 0$ com $b = \|B\|$.

## O teorema de Kato-Rellich e a série de Neumann para a resolvente

O teorema de Kato-Rellich garante que se $A$ é autoadjunto e $B$ é simétrico com $A$-limite $a_0 < 1$, então $A + B$ é autoadjunto em $\mathcal{D}(A)$ e essencialmente autoadjunto em qualquer núcleo de $A$. A prova reduz a autoadjunção à sobrejetividade de $A + B \pm i\mu I$ para $\mu > 0$ suficientemente grande: fatorando $(A \pm i\mu I)$ obtém-se $I + B(A \pm i\mu I)^{-1}$, cuja norma de perturbação $\|B(A \pm i\mu I)^{-1}\| \le a + b/\mu$ cai estritamente abaixo de 1 para $\mu > b/(1-a)$, tornando-o invertível por uma série de Neumann convergente.

## Aplicação a potenciais de Coulomb e L^2 + L^infinito

Em $\mathbb{R}^3$, a imersão de Sobolev fornece $\|\psi\|_\infty \le c_1\|\Delta\psi\|_2 + c_2\|\psi\|_2$ com $c_1$ arbitrariamente pequeno. Dividindo o potencial de Coulomb $V(x) = -Z/|x|$ em uma parte de curto alcance quadrado-integrável $V_1 = V\mathbf{1}_{|x|\le R} \in L^2(\mathbb{R}^3)$ e uma cauda limitada $V_2 = V\mathbf{1}_{|x|>R} \in L^{\infty}(\mathbb{R}^3)$ mostra-se que $V$ é infinitesimalmente $(-\Delta)$-limitado ($a_0 = 0$). Portanto, $H = -\Delta - Z/|x|$ é autoadjunto no espaço de Sobolev $\mathcal{D}(-\Delta) = H^2(\mathbb{R}^3)$ e limitado inferiormente!

## Definição

Sejam $A$ e $B$ operadores lineares em um espaço de Hilbert $\mathcal{H}$. O operador $B$ é **relativamente limitado em relação a $A$** (ou **$A$-limitado**) se $\mathcal{D}(A) \subset \mathcal{D}(B)$ e existem constantes reais $a \ge 0$ e $b \ge 0$ tais que
$$\|B\psi\| \le a\|A\psi\| + b\|\psi\| \qquad \text{para todo }\psi \in \mathcal{D}(A).$$
O **limite relativo** ($A$-limite) de $B$ é $a_0 = \inf\{a \ge 0 : \exists\, b \ge 0 \text{ satisfazendo a desigualdade acima}\}$.

## Teorema

**Teorema de Kato-Rellich.** Seja $A$ autoadjunto em $\mathcal{D}(A) \subset \mathcal{H}$ e seja $B$ simétrico com $\mathcal{D}(A) \subset \mathcal{D}(B)$ e $A$-limite $a_0 < 1$ (de modo que $\|B\psi\| \le a\|A\psi\| + b\|\psi\|$ para algum $0 \le a < 1$ e $b \ge 0$). Então:
1. $A + B$ é autoadjunto em $\mathcal{D}(A + B) = \mathcal{D}(A)$;
2. $A + B$ é essencialmente autoadjunto em qualquer núcleo de $A$;
3. Se $A \ge m I$ é limitado inferiormente, então $A + B$ é limitado inferiormente por $m - \max\!\left(\frac{b}{1-a},\, a|m| + b\right)$.

## Demonstração

Como $A$ e $B$ são simétricos em $\mathcal{D}(A)$, $A + B$ é simétrico em $\mathcal{D}(A)$. Pelo critério fundamental de autoadjunção, basta encontrar $\mu > 0$ tal que $\operatorname{Ran}(A + B \pm i\mu I) = \mathcal{H}$. Como $A$ é autoadjunto, $(A \pm i\mu I) \colon \mathcal{D}(A) \to \mathcal{H}$ é bijetora para todo $\mu > 0$. Pelo teorema espectral para $A$, para qualquer $\phi \in \mathcal{H}$ e $\psi = (A \pm i\mu I)^{-1}\phi \in \mathcal{D}(A)$:
$$\|A\psi\| = \|A(A \pm i\mu I)^{-1}\phi\| \le \|\phi\|, \qquad \|\psi\| = \|(A \pm i\mu I)^{-1}\phi\| \le \frac{1}{\mu}\|\phi\|$$
(pois $|\lambda/(\lambda \pm i\mu)| \le 1$ e $|1/(\lambda \pm i\mu)| \le 1/\mu$ para todo $\lambda \in \mathbb{R}$). Substituindo no limite relativo obtém-se
$$\|B(A \pm i\mu I)^{-1}\phi\| \le a\|A\psi\| + b\|\psi\| \le \left(a + \frac{b}{\mu}\right)\|\phi\|.$$
Como $a < 1$, podemos escolher $\mu > \frac{b}{1 - a}$ de modo que $q = a + \frac{b}{\mu} < 1$. Então o operador limitado $K_\pm = B(A \pm i\mu I)^{-1}$ tem $\|K_\pm\| \le q < 1$, logo $I + K_\pm$ é invertível em $\mathcal{H}$ pela série de Neumann convergente $\sum_{k=0}^\infty (-K_\pm)^k$. Por fim,
$$(A + B \pm i\mu I)(A \pm i\mu I)^{-1} = I + B(A \pm i\mu I)^{-1} = I + K_\pm$$
é sobrejetora sobre $\mathcal{H}$, o que força $\operatorname{Ran}(A + B \pm i\mu I) = \mathcal{H}$. Portanto, $A + B$ é autoadjunto em $\mathcal{D}(A)$.

## Exemplo resolvido

Suponha que $A$ seja um hamiltoniano autoadjunto não negativo ($A \ge 0$) e $B$ seja uma perturbação simétrica satisfazendo $\|B\psi\| \le 0.4\|A\psi\| + 12\|\psi\|$ para todo $\psi \in \mathcal{D}(A)$. Como $a = 0.4 < 1$, Kato-Rellich se aplica. Para tornar a razão de contração de Neumann $q = a + b/\mu$ estritamente menor que 1, exigimos
$$0.4 + \frac{12}{\mu} < 1 \iff \frac{12}{\mu} < 0.6 \iff \mu > 20.$$
Escolhendo $\mu = 30$ obtém-se $\|B(A \pm 30iI)^{-1}\| \le 0.4 + 12/30 = 0.8 < 1$. Além disso, como $A \ge 0$, o teorema garante a cota inferior para a energia do estado fundamental
$$A + B \ge -\frac{b}{1 - a}I = -\frac{12}{0.6}I = -20I.$$

## Contraexemplo

A desigualdade estrita $a < 1$ não pode ser relaxada para $a = 1$ em geral. Tome qualquer operador autoadjunto ilimitado $A$ em $\mathcal{D}(A)$ e defina $B = -A$. Claramente $B$ é simétrico em $\mathcal{D}(A)$ com $\|B\psi\| = 1\cdot\|A\psi\| + 0\cdot\|\psi\|$, logo seu $A$-limite é $a_0 = 1$. No entanto, $A + B = 0|_{\mathcal{D}(A)}$ não é fechado (e portanto não é autoadjunto!) em $\mathcal{D}(A)$ sempre que $\mathcal{D}(A) \neq \mathcal{H}$. Para um exemplo físico com $a_0 = 1$ em $L^2(\mathbb{R}^3)$, a desigualdade de Hardy mostra que $V(x) = -\frac{\gamma}{|x|^2}$ perde a autoadjunção em $H^2(\mathbb{R}^3)$ assim que o acoplamento ultrapassa o limiar crítico $\gamma = 1/4$ (queda para o centro).

### Erro comum

Os estudantes às vezes verificam apenas $\|B\psi\| \le C\|\psi\|$ em um subespaço ou esquecem de verificar a simetria de $B$, ou então supõem que um limite relativo $a < 1$ implica que $B$ é limitado. Um potencial singular ilimitado como $-Z/|x|$ tem $a_0 = 0$ em relação a $-\Delta$ em 3D, de modo que a limitação relativa é muito mais geral que a limitação, mas ainda exige $\mathcal{D}(A) \subset \mathcal{D}(B)$ e $a < 1$.

## Conceitos relacionados

Esta aula se baseia em Extensões simétricas e índices de deficiência de von Neumann e Espaços de Sobolev em domínios. Ela fornece a base para a Extensão de Friedrichs e formas quadráticas semilimitadas e Espectro discreto e essencial de operadores de Schrödinger.
