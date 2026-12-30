# Espectro discreto e essencial de operadores de Schrödinger

Um hamiltoniano atômico $H = -\Delta + V(x)$ em $L^2(\mathbb{R}^d)$ exibe dois regimes físicos nitidamente diferentes: estados ligados, presos nas proximidades do núcleo em energias quantizadas negativas, e estados de espalhamento, que escapam para o infinito espacial ao longo de um contínuo de energias positivas. A teoria espectral formaliza essa dicotomia particionando o espectro $\sigma(H)$ no **espectro discreto** $\sigma_{\mathrm{disc}}(H)$ (autovalores isolados de multiplicidade finita) e no **espectro essencial** $\sigma_{\mathrm{ess}}(H)$ (o complemento estável, invariante sob perturbações relativamente compactas). O teorema do espectro essencial de Weyl explica por que potenciais de curto alcance e potenciais coulombianos deixam $\sigma_{\mathrm{ess}}(-\Delta + V) = [0, \infty)$ intacto, ao mesmo tempo que criam estados ligados negativos abaixo de zero.

## Particionando o espectro por meio de sequências de Weyl

Para um operador autoadjunto $H$, um número real $\lambda$ pertence a $\sigma(H)$ se, e somente se, existe uma **sequência de Weyl** normalizada $\{\psi_n\} \subset \mathcal{D}(H)$ ($\|\psi_n\| = 1$) tal que $\|(H - \lambda I)\psi_n\| \to 0$. O ponto $\lambda$ pertence ao **espectro essencial** $\sigma_{\mathrm{ess}}(H)$ se, e somente se, existe uma sequência de Weyl *singular* — uma que converge fracamente para zero ($\psi_n \rightharpoonup 0$), o que impede que os estados permaneçam localizados em qualquer autoespaço de dimensão finita. O complemento $\sigma_{\mathrm{disc}}(H) = \sigma(H) \setminus \sigma_{\mathrm{ess}}(H)$ consiste precisamente dos autovalores isolados de multiplicidade geométrica finita.

## O teorema de Weyl e potenciais relativamente compactos

Um operador simétrico $V$ é **$H_0$-compacto** se $V(H_0 - zI)^{-1}$ é um operador compacto para algum (e, portanto, para todo) $z \in \rho(H_0)$. O teorema de Weyl demonstra que acrescentar qualquer perturbação $H_0$-compacta deixa o espectro essencial inalterado: $\sigma_{\mathrm{ess}}(H_0 + V) = \sigma_{\mathrm{ess}}(H_0)$. Para $H_0 = -\Delta$ em $L^2(\mathbb{R}^d)$, a transformada de Fourier identifica $\sigma_{\mathrm{ess}}(-\Delta) = [0, \infty)$. Qualquer potencial decrescente $V \in L^2(\mathbb{R}^3) + L^{\infty}_0(\mathbb{R}^3)$ (em que $L^{\infty}_0$ se anula no infinito), incluindo o potencial coulombiano $-Z/|x|$, é $(-\Delta)$-compacto, garantindo $\sigma_{\mathrm{ess}}(-\Delta + V) = [0, \infty)$.

## Potenciais confinantes e espectro puramente discreto

Reciprocamente, quando $V(x) \to +\infty$ à medida que $|x| \to \infty$ (como no oscilador harmônico $V(x) = \omega^2|x|^2$), a resolvente $(-\Delta + V + cI)^{-1}$ é compacta pelo teorema de Rellich-Kondrachov. Consequentemente, $\sigma_{\mathrm{ess}}(H) = \emptyset$: todo o espectro consiste em autovalores isolados de multiplicidade finita $\lambda_1 \le \lambda_2 \le \dots \to +\infty$ e nenhuma partícula pode escapar para o infinito.

## Definição

Seja $H$ um operador autoadjunto em um espaço de Hilbert $\mathcal{H}$ com medida espectral $E_H$.
1. O **espectro discreto** $\sigma_{\mathrm{disc}}(H)$ é o conjunto dos $\lambda \in \sigma(H)$ que são pontos isolados de $\sigma(H)$ com autoespaço de dimensão finita $\dim \operatorname{Ran} E_H(\{\lambda\}) < \infty$.
2. O **espectro essencial** é $\sigma_{\mathrm{ess}}(H) = \sigma(H) \setminus \sigma_{\mathrm{disc}}(H)$, compreendendo todos os pontos de acumulação de $\sigma(H)$, todo o espectro contínuo e todos os autovalores de multiplicidade infinita.

## Teorema

**Teorema do espectro essencial de Weyl.** Sejam $H_0$ e $H$ operadores autoadjuntos em $\mathcal{H}$. Se a diferença de resolventes $(H - zI)^{-1} - (H_0 - zI)^{-1}$ é compacta para algum $z \in \rho(H) \cap \rho(H_0)$ (em particular, se $H = H_0 + V$, em que $V$ é $H_0$-compacto), então
$$\sigma_{\mathrm{ess}}(H) = \sigma_{\mathrm{ess}}(H_0).$$

## Demonstração

Usamos o critério de Weyl: $\lambda \in \sigma_{\mathrm{ess}}(A)$ se, e somente se, existe uma sequência $\psi_n \in \mathcal{D}(A)$ com $\|\psi_n\| = 1$, $\psi_n \rightharpoonup 0$ fracamente e $\|(A - \lambda I)\psi_n\| \to 0$. Fixe $z = i$ e sejam $R_0 = (H_0 - iI)^{-1}$, $R = (H - iI)^{-1}$, de modo que $K = R - R_0$ é compacto.

Tome qualquer $\lambda \in \sigma_{\mathrm{ess}}(H_0)$ e seja $\{\psi_n\} \subset \mathcal{D}(H_0)$ uma sequência de Weyl singular para $H_0$ em $\lambda$: $\|\psi_n\| = 1$, $\psi_n \rightharpoonup 0$ e $\|(H_0 - \lambda I)\psi_n\| \to 0$. Aplique $R_0$ a $(H_0 - \lambda I)\psi_n = (H_0 - iI)\psi_n + (i - \lambda)\psi_n$:
$$\bigl(R_0 - (\lambda - i)^{-1}I\bigr)\psi_n = -(\lambda - i)^{-1} R_0 (H_0 - \lambda I)\psi_n \to 0 \quad \text{em norma}.$$
Agora defina $\phi_n = (\lambda - i) R \psi_n \in \mathcal{D}(H)$. Como $K = R - R_0$ é compacto e $\psi_n \rightharpoonup 0$, temos $\|K\psi_n\| \to 0$. Portanto,
$$\phi_n - \psi_n = (\lambda - i)(R - R_0)\psi_n + (\lambda - i)\bigl(R_0 - (\lambda - i)^{-1}I\bigr)\psi_n \to 0 \quad \text{em norma}.$$
Consequentemente, $\|\phi_n\| \to 1$ e $\phi_n \rightharpoonup 0$. Além disso,
$$(H - \lambda I)\phi_n = (\lambda - i)(H - iI + (i - \lambda)I)R\psi_n = (\lambda - i)\bigl(\psi_n - (\lambda - i)R\psi_n\bigr) = (\lambda - i)(\psi_n - \phi_n) \to 0.$$
Normalizando $\tilde{\phi}_n = \phi_n/\|\phi_n\|$, obtém-se uma sequência de Weyl singular para $H$ em $\lambda$, o que prova $\sigma_{\mathrm{ess}}(H_0) \subset \sigma_{\mathrm{ess}}(H)$. Trocando os papéis de $H_0$ e $H$, obtém-se $\sigma_{\mathrm{ess}}(H) = \sigma_{\mathrm{ess}}(H_0)$.

## Exemplo resolvido

Considere o operador de Schrödinger hidrogenoide $H = -\frac{1}{2}\Delta - \frac{Z}{|x|}$ em $L^2(\mathbb{R}^3)$ (unidades atômicas $\hbar = m = e = 1$) com $Z = 3$. Como $-3/|x| \in L^2(\mathbb{R}^3) + L^{\infty}_0(\mathbb{R}^3)$ é $(-\frac{1}{2}\Delta)$-compacto, o teorema de Weyl fornece $\sigma_{\mathrm{ess}}(H) = [0, \infty)$. Abaixo do limiar 0, o espectro discreto consiste nos autovalores de Bohr
$$E_n = -\frac{Z^2}{2n^2} = -\frac{9}{2n^2}, \qquad n = 1, 2, 3, \dots,$$
com multiplicidade $n^2$ (ignorando o spin). Para $n = 1$, $E_1 = -4,5$ (multiplicidade 1); para $n = 2$, $E_2 = -1,125$ (multiplicidade 4); para $n = 3$, $E_3 = -0,5$ (multiplicidade 9). Observe que $E_n \to 0$, de modo que $0 \in \sigma_{\mathrm{ess}}(H)$ é um ponto de acumulação de $\sigma_{\mathrm{disc}}(H)$.

## Contraexemplo

Se o potencial não decai no infinito, $V$ deixa de ser $(-\Delta)$-compacto e $\sigma_{\mathrm{ess}}(H)$ se desloca ou desaparece. Primeiro, acrescentar uma constante não nula $V(x) \equiv V_0 = 5$ desloca o espectro essencial para $[5, \infty) \neq [0, \infty)$, pois $V_0(-\Delta + I)^{-1}$ não é compacto em $\mathbb{R}^d$. Segundo, para um oscilador harmônico $H = -\frac{d^2}{dx^2} + x^2$ em $L^2(\mathbb{R})$, $V(x) = x^2 \to +\infty$ produz $\sigma_{\mathrm{ess}}(H) = \emptyset$ e espectro discreto $\{2k + 1 : k \ge 0\}$, apagando completamente o contínuo $[0, \infty)$ de $-\frac{d^2}{dx^2}$.

### Erro comum

Os estudantes frequentemente confundem $\sigma_{\mathrm{ess}}(H)$ com o espectro contínuo $\sigma_{\mathrm{cont}}(H)$ e supõem que um autovalor nunca pode pertencer ao espectro essencial. Um autovalor de multiplicidade infinita (como um nível de Landau $\hbar\omega_c(n + 1/2)$ em um campo magnético uniforme) ou um autovalor imerso dentro de um contínuo (como um estado ligado de Wigner-von Neumann) pertence a $\sigma_{\mathrm{ess}}(H)$, e não a $\sigma_{\mathrm{disc}}(H)$.

## Conceitos relacionados

Esta aula se baseia em Limitação relativa e o teorema de Kato-Rellich e em Espectro essencial. Ela fornece a base para o princípio min-max de Courant-Fischer para autovalores.
