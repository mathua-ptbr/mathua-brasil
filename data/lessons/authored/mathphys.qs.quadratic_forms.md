# Extensão de Friedrichs e formas quadráticas semilimitadas

Muitos potenciais fisicamente singulares — como o poço delta de Dirac unidimensional \(V(x) = -\alpha\delta(x)\) ou potenciais de potência inversa altamente singulares — não levam \(H^2\) em \(L^2\), de modo que o teorema de perturbação de operadores de Kato-Rellich nem sequer pode ser enunciado para eles. No entanto, seu *valor esperado de energia* \(\int (|\psi'|^2 + V|\psi|^2)\,dx\) permanece completamente bem definido no espaço de Sobolev maior \(H^1\). A teoria das formas quadráticas desloca o foco do operador \(H\psi\) para a forma de energia \(q(\psi, \psi)\), permitindo que o teorema de representação de Riesz-Lax-Milgram produza um único operador autoadjunto distinguido — a extensão de Friedrichs — para todo operador simétrico semilimitado densamente definido.

## Formas quadráticas fechadas semilimitadas

Uma forma sesquilinear \(q \colon \mathcal{Q}(q) \times \mathcal{Q}(q) \to \mathbb{C}\) (antilinear na primeira entrada, linear na segunda) em um subespaço denso \(\mathcal{Q}(q) \subset \mathcal{H}\) é **simétrica** se \(q(\phi, \psi) = \overline{q(\psi, \phi)}\) e **semilimitada** (limitada inferiormente por \(m \in \mathbb{R}\)) se \(q(\psi, \psi) \ge m\|\psi\|^2\) para todo \(\psi \in \mathcal{Q}(q)\). Tomando \(\gamma = 1 - m\), a forma deslocada define um produto interno \(\langle \phi, \psi \rangle_{+1} = q(\phi, \psi) + \gamma\langle \phi, \psi \rangle\) em \(\mathcal{Q}(q)\). A forma \(q\) é **fechada** quando \((\mathcal{Q}(q), \|\cdot\|_{+1})\) é um espaço de Hilbert completo e **fechável** quando seu completamento se imerge continuamente em \(\mathcal{H}\).

## Primeiro teorema de representação e perturbações KLMN

O **primeiro teorema de representação** estabelece uma correspondência biunívoca entre formas quadráticas semilimitadas fechadas densamente definidas \(q\) e operadores autoadjuntos semilimitados \(A\) via \(q(\phi, \psi) = \langle \phi, A\psi \rangle\) para \(\phi \in \mathcal{Q}(q)\) e \(\psi \in \mathcal{D}(A) \subset \mathcal{Q}(q)\). Como corolário, o **teorema KLMN** (Kato-Lions-Lax-Milgram-Nelson) mostra que se uma forma simétrica \(\beta\) é relativamente limitada em forma por \(q_0\) com cota de forma \(a < 1\) (\(|\beta(\psi, \psi)| \le a q_0(\psi, \psi) + b\|\psi\|^2\)), então \(q_0 + \beta\) é fechada em \(\mathcal{Q}(q_0)\) e define um único operador autoadjunto \(H\) — mesmo quando \(\beta\) é uma distribuição como \(-\alpha\delta(x)\)!

## Construção da extensão de Friedrichs

Todo operador simétrico densamente definido \(S\) que satisfaz \(\langle \psi, S\psi \rangle \ge m\|\psi\|^2\) gera uma forma quadrática fechável \(q_S(\phi, \psi) = \langle \phi, S\psi \rangle\) em \(\mathcal{D}(S)\). Tomando o fecho \(\bar{q}_S\) obtém-se um domínio de forma completo \(\mathcal{Q}(\bar{q}_S) \subset \mathcal{H}\) cujo operador autoadjunto associado \(S_F\) é a **extensão de Friedrichs** de \(S\). Entre todas as extensões autoadjuntas de \(S\), \(S_F\) é unicamente caracterizada por \(\mathcal{D}(S_F) \subset \mathcal{Q}(\bar{q}_S)\) e preserva exatamente a mesma cota inferior \(S_F \ge m I\).

## Definição

Seja \(S\) um operador simétrico densamente definido em \(\mathcal{H}\) que é semilimitado inferiormente: \(\langle \psi, S\psi \rangle \ge m\|\psi\|^2\) para todo \(\psi \in \mathcal{D}(S)\). Seja \(\mathcal{H}_+ = \mathcal{Q}(\bar{q}_S)\) o completamento de \(\mathcal{D}(S)\) na norma \(\|\psi\|_+ = \sqrt{\langle \psi, (S + (1 - m)I)\psi \rangle}\). A **extensão de Friedrichs** \(S_F\) é a restrição de \(S^{*}\) a \(\mathcal{D}(S_F) = \mathcal{D}(S^{*}) \cap \mathcal{H}_+\).

## Teorema

**Teorema da Extensão de Friedrichs.** Seja \(S\) um operador simétrico densamente definido em \(\mathcal{H}\) com \(\langle \psi, S\psi \rangle \ge m\|\psi\|^2\) para todo \(\psi \in \mathcal{D}(S)\). Então \(S_F\) é uma extensão autoadjunta de \(S\) com a mesma cota inferior \(m\):
$$\langle \psi, S_F\psi \rangle \ge m\|\psi\|^2 \qquad \text{para todo }\psi \in \mathcal{D}(S_F).$$
Além disso, \(S_F\) é a única extensão autoadjunta de \(S\) cujo domínio está contido no fecho da forma \(\mathcal{H}_+\).

## Demonstração

Deslocando \(S\) para \(T = S + (1 - m)I\), podemos supor sem perda de generalidade que \(\langle \psi, T\psi \rangle \ge \|\psi\|^2\) em \(\mathcal{D}(T)\). Defina o produto interno \(\langle \phi, \psi \rangle_+ = \langle \phi, T\psi \rangle\) em \(\mathcal{D}(T)\). Como \(\|\psi\|_+ \ge \|\psi\|\), a inclusão \(j \colon \mathcal{D}(T) \hookrightarrow \mathcal{H}\) é limitada de norma \(\le 1\) e se estende continuamente a \(j \colon \mathcal{H}_+ \to \mathcal{H}\). Crucialmente, \(j\) é injetora (fechabilidade de \(q_T\)): se \(\{\psi_n\} \subset \mathcal{D}(T)\) é de Cauchy em \(\|\cdot\|_+\) com \(\|\psi_n\| \to 0\), então para todo \(k\),
$$\|\psi_k\|_+^2 = \lim_{n \to \infty} \langle \psi_k, \psi_n \rangle_+ = \lim_{n \to \infty} \langle T\psi_k, \psi_n \rangle = 0,$$
logo \(\psi_n \to 0\) em \(\mathcal{H}_+\). Assim, \(\mathcal{H}_+\) se imerge contínua e densamente em \(\mathcal{H}\).

Para todo \(f \in \mathcal{H}\), o funcional linear \(\ell_f(\phi) = \langle \phi, f \rangle\) satisfaz \(|\ell_f(\phi)| \le \|f\|\,\|\phi\| \le \|f\|\,\|\phi\|_+\) em \(\mathcal{H}_+\). Pelo teorema de representação de Riesz em \((\mathcal{H}_+, \langle \cdot, \cdot \rangle_+)\), existe um único \(u = Rf \in \mathcal{H}_+\) tal que
$$\langle \phi, u \rangle_+ = \langle \phi, f \rangle \qquad \text{para todo }\phi \in \mathcal{H}_+.$$
Restringindo \(\phi\) a \(\mathcal{D}(T)\) obtém-se \(\langle T\phi, u \rangle = \langle \phi, f \rangle\), o que significa que \(u \in \mathcal{D}(T^{*})\) e \(T^{*}u = f\). Portanto, \(R \colon \mathcal{H} \to \mathcal{D}(T^{*}) \cap \mathcal{H}_+\) é uma inversa limitada, simétrica e injetora de \(T_F = T^{*}|_{\mathcal{D}(T^{*})\cap\mathcal{H}_+}\) com \(\operatorname{Ran}(T_F) = \mathcal{H}\). Como \(T_F\) é simétrico e sobrejetor em \(\mathcal{H}\), \(T_F\) é autoadjunto com \(T_F \ge I\). Deslocando de volta por \((1 - m)I\) obtém-se \(S_F = T_F - (1 - m)I\), que é autoadjunto com \(S_F \ge mI\).

## Exemplo resolvido

Considere \(S = -\frac{d^2}{dx^2}\) em \(\mathcal{H} = L^2(0, L)\) com domínio minimal \(\mathcal{D}(S) = C_c^{\infty}(0, L)\) e comprimento \(L = \pi\). A integração por partes dá \(q_S(\psi, \psi) = \int_0^\pi |\psi'(x)|^2\,dx \ge 0\) (logo \(m = 0\)). O completamento de \(C_c^{\infty}(0, \pi)\) na norma \(\sqrt{\|\psi'\|_2^2 + \|\psi\|_2^2}\) é o espaço de Sobolev \(H_0^1(0, \pi) = \{\psi \in H^1(0, \pi) : \psi(0) = \psi(\pi) = 0\}\). Intersectando com \(\mathcal{D}(S^{*}) = H^2(0, \pi)\) obtém-se
$$\mathcal{D}(S_F) = H^2(0, \pi) \cap H_0^1(0, \pi),$$
que é o **laplaciano de Dirichlet** com autovalor do estado fundamental \(\lambda_1 = (\pi/L)^2 = 1\) (satisfazendo \(\lambda_1 \ge 0\)). Em contraste, a extensão de Neumann tem domínio de forma \(H^1(0, \pi) \supsetneq H_0^1(0, \pi)\) e autovalores \(k^2\) (\(k \ge 0\)). Para um poço delta \(q(\psi, \psi) = \int_{\mathbb{R}} |\psi'|^2\,dx - \alpha|\psi(0)|^2\) em \(H^1(\mathbb{R})\) com \(\alpha = 6\), a única energia de estado ligado é \(E_0 = -\alpha^2/4 = -9\).

## Contraexemplo

Abandonar a semilimitação quebra a construção, e abandonar a fechabilidade impede que uma forma represente um operador. Primeiro, em \(L^2(\mathbb{R})\), a forma de avaliação pontual \(q(\phi, \psi) = \overline{\phi(0)}\psi(0)\) definida em \(C_c^{\infty}(\mathbb{R})\) é não negativa (\(q(\psi, \psi) \ge 0\)), mas **não é fechável** em \(L^2(\mathbb{R})\): tome funções suaves de suporte compacto \(\psi_n\) com suporte em \([-1/n, 1/n]\), \(\psi_n(0) = 1\) e \(0 \le \psi_n \le 1\); então \(\|\psi_n\|_{L^2} \to 0\) enquanto \(q(\psi_n, \psi_n) = 1 \not\to 0\). Assim, \(q\) não corresponde a nenhum operador autoadjunto em \(L^2(\mathbb{R})\) (somente após adicionar o termo cinético \(\int |\psi'|^2\,dx\) a imersão de Sobolev controla \(|\psi(0)|^2\) e restaura a fechabilidade).

### Erro comum

Os estudantes frequentemente supõem que a extensão de Friedrichs é a *única* extensão autoadjunta de um operador semilimitado, ou que todas as extensões autoadjuntas compartilham a mesma cota inferior \(m\). De fato, \(S = -\frac{d^2}{dx^2}\) em \(C_c^{\infty}(0, \infty)\) é estritamente positivo (\(m = 0\)), mas suas extensões de Robin \(\psi'(0) = -\gamma\psi(0)\) (\(\gamma > 0\)) têm cada uma um autovalor de estado ligado estritamente negativo \(-\gamma^2 < 0\); a extensão de Friedrichs (Dirichlet, \(\psi(0) = 0\)) é simplesmente a extensão *mais rígida*, que maximiza a cota inferior.

## Conceitos relacionados

Esta aula se baseia em Limitação relativa e o teorema de Kato-Rellich e no teorema de Lax-Milgram. Ela fornece a base rigorosa para interações pontuais e problemas de valor de contorno singulares em mecânica quântica.
