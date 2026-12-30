# Operadores tensoriais esféricos e o teorema de Wigner-Eckart

Calcular elementos de matriz $\langle j', m' | O | j, m \rangle$ de operadores de multipolo eletromagnético (dipolo elétrico, dipolo magnético, quadrupolo elétrico) entre autoestados de momento angular atômico pareceria exigir a avaliação de $(2j'+1)(2k+1)(2j+1)$ integrais separadas. O teorema de Wigner-Eckart revela uma simplificação profunda governada puramente pela simetria rotacional $\mathrm{SU}(2)$: todo elemento de matriz de um operador tensorial esférico de posto $k$ fatora-se em um coeficiente de Clebsch-Gordan geométrico universal — completamente independente das funções de onda radiais e da física da interação — vezes um único elemento de matriz reduzido $\langle j' \| T^{(k)} \| j \rangle$ independente de todos os números quânticos magnéticos $m, q, m'$.

## Operadores tensoriais esféricos e as regras de comutação de Racah

Uma coleção de $2k+1$ operadores $T^{(k)}_q$ ($q = -k, -k+1, \dots, k$, onde $k \in \mathbb{Z}_{\ge 0}$) forma um **operador tensorial esférico irredutível de posto $k$** se ele se transforma sob rotações $\mathrm{SU}(2)$ $U(R)$ pela matriz $D$ de Wigner de spin $k$: $U(R) T^{(k)}_q U(R)^{-1} = \sum_{q'=-k}^k D^{(k)}_{q'q}(R)\,T^{(k)}_{q'}$. Infinitesimalmente, isso é equivalente às relações de comutação de Racah:
$$[J_3, T^{(k)}_q] = q\,T^{(k)}_q, \qquad [J_{\pm}, T^{(k)}_q] = \sqrt{k(k+1) - q(q \pm 1)}\,T^{(k)}_{q \pm 1}.$$
Escalares ($H, \mathbf{r}\cdot\mathbf{p}$) têm posto $k = 0$ (1 componente), vetores ($\mathbf{r}, \mathbf{J}$) têm posto $k = 1$ (3 componentes: $T^{(1)}_{\pm 1} = \mp \frac{1}{\sqrt{2}}(V_x \pm i V_y)$, $T^{(1)}_0 = V_z$) e tensores de quadrupolo simétricos e sem traço têm posto $k = 2$ (5 componentes).

## Fatoração e lema de Schur

Para spin inicial $j$ fixo e posto tensorial $k$, a aplicação $\Phi \colon D^{(k)} \otimes D^{(j)} \to \mathcal{H}$ que envia $|k, q\rangle \otimes |\alpha, j, m\rangle \mapsto T^{(k)}_q |\alpha, j, m\rangle$ é um entrelaçador $\mathrm{SU}(2)$-equivariante. Como a decomposição de Clebsch-Gordan $D^{(k)} \otimes D^{(j)} \cong \bigoplus_{J = |j-k|}^{j+k} D^{(J)}$ é **livre de multiplicidade** (cada spin $J$ aparece no máximo uma vez!), o lema de Schur força a projeção de $\Phi$ sobre qualquer somando irredutível alvo $|\alpha', j', m'\rangle$ a ser um único múltiplo escalar da projeção canônica de Clebsch-Gordan.

## Regras de seleção e razões entre elementos de matriz

Como $\langle j', m' | T^{(k)}_q | j, m \rangle = \langle j, m; k, q | j', m' \rangle \langle j' \| T^{(k)} \| j \rangle$ (convenções de normalização às vezes dividem por $\sqrt{2j'+1}$), o elemento de matriz se anula identicamente a menos que duas **regras de seleção** sejam satisfeitas:
1. Regra magnética: $m' = m + q$;
2. Desigualdade triangular: $|j - k| \le j' \le j + k$ (com $j + k - j' \in \mathbb{Z}$).
Além disso, a razão entre quaisquer dois elementos de matriz permitidos dentro do mesmo multipleto $(j', k, j)$ é igual à razão de seus coeficientes de Clebsch-Gordan — fornecendo razões exatas do fator $g$ de Landé e das intensidades das linhas Zeeman sem resolver nenhuma equação diferencial radial.

## Definição

Um **operador tensorial esférico de posto $k$** ($k \in \mathbb{Z}_{\ge 0}$) é um conjunto de $2k+1$ operadores $\{T^{(k)}_q : q = -k, \dots, k\}$ em um espaço de Hilbert que carrega uma representação $\mathrm{SU}(2)$ $U$ tal que
$$[J_3, T^{(k)}_q] = q\,T^{(k)}_q, \qquad [J_{\pm}, T^{(k)}_q] = \sqrt{k(k+1) - q(q \pm 1)}\,T^{(k)}_{q \pm 1}$$
em um domínio invariante comum (em unidades $\hbar = 1$).

## Teorema

**Teorema de Wigner-Eckart.** Seja $\{T^{(k)}_q\}$ um operador tensorial esférico de posto $k$, e sejam $|\alpha, j, m\rangle$ e $|\alpha', j', m'\rangle$ autoestados padrão de momento angular (onde $\alpha, \alpha'$ denotam números quânticos invariantes por rotação). Então existe um único escalar complexo $\langle \alpha', j' \| T^{(k)} \| \alpha, j \rangle$, independente de $m$, $q$ e $m'$, tal que
$$\langle \alpha', j', m' | T^{(k)}_q | \alpha, j, m \rangle = \langle j, m;\, k, q \mid j', m' \rangle\,\langle \alpha', j' \| T^{(k)} \| \alpha, j \rangle.$$

## Demonstração

Considere o espaço auxiliar de produto tensorial $V = D^{(k)} \otimes D^{(j)}$ com base de produto padrão $|k, q\rangle \otimes |\alpha, j, m\rangle$, sobre o qual $\mathrm{SU}(2)$ age via $J^{\mathrm{tot}}_a = J^{(k)}_a \otimes I + I \otimes J^{(j)}_a$. Defina a aplicação linear $\Psi \colon V \to \mathcal{H}$ por $\Psi(|k, q\rangle \otimes |\alpha, j, m\rangle) = T^{(k)}_q |\alpha, j, m\rangle$. Verifique a $\mathrm{SU}(2)$-equivariância usando a identidade de comutadores de Racah $J_a T^{(k)}_q = [J_a, T^{(k)}_q] + T^{(k)}_q J_a$:
$$J_a \Psi(|k, q\rangle \otimes |\alpha, j, m\rangle) = [J_a, T^{(k)}_q]|\alpha, j, m\rangle + T^{(k)}_q J_a |\alpha, j, m\rangle = \Psi\bigl((J^{(k)}_a \otimes I + I \otimes J^{(j)}_a)(|k, q\rangle \otimes |\alpha, j, m\rangle)\bigr).$$
Assim, $\Psi$ entrelaça as ações de $\mathrm{SU}(2)$. Agora expanda o domínio na base acoplada $|J, M\rangle_{\mathrm{c}} = \sum_{m, q} \langle j, m; k, q | J, M \rangle\, |k, q\rangle \otimes |\alpha, j, m\rangle$, onde $J$ varia de $|j-k|$ a $j+k$ com multiplicidade 1. Para um multipleto alvo fixo $\mathcal{H}_{\alpha', j'} = \operatorname{span}\{|\alpha', j', m'\rangle\}$, seja $P_{\alpha', j'}$ a projeção ortogonal sobre $\mathcal{H}_{\alpha', j'}$ (que também entrelaça $\mathrm{SU}(2)$). Então a composta $F = P_{\alpha', j'} \circ \Psi|_{D^{(J)}} \colon D^{(J)} \to \mathcal{H}_{\alpha', j'}$ é um entrelaçador entre representações irredutíveis de $\mathrm{SU}(2)$.

Pelo lema de Schur, $F = 0$ se $J \neq j'$; se $J = j'$ (o que exige $|j-k| \le j' \le j+k$), $F$ é um múltiplo escalar $c\,I$ da identificação canônica de bases $|j', m'\rangle_{\mathrm{c}} \mapsto |\alpha', j', m'\rangle$. Invertendo a mudança de base ortogonal de Clebsch-Gordan, obtém-se $|k, q\rangle \otimes |\alpha, j, m\rangle = \sum_{J, M} \langle j, m; k, q | J, M \rangle |J, M\rangle_{\mathrm{c}}$. Aplicando $\langle \alpha', j', m' | \Psi(\cdot)$ retém apenas o termo $J = j', M = m'$, resultando em $\langle \alpha', j', m' | T^{(k)}_q | \alpha, j, m \rangle = c\,\langle j, m; k, q | j', m' \rangle$ com $c = \langle \alpha', j' \| T^{(k)} \| \alpha, j \rangle$ independente de $m, q, m'$.

## Exemplo resolvido

Considere um operador vetorial de posto 1 (o próprio momento angular $\mathbf{J}$, com $T^{(1)}_0 = J_z$) agindo dentro de um multipleto $j = 2$ ($j' = j = 2$). Usando o coeficiente de Clebsch-Gordan padrão $\langle j, m; 1, 0 | j, m \rangle = \frac{m}{\sqrt{j(j+1)}}$, o teorema de Wigner-Eckart fornece
$$m = \langle j, m | J_z | j, m \rangle = \frac{m}{\sqrt{j(j+1)}}\,\langle j \| J \| j \rangle \implies \langle j \| J \| j \rangle = \sqrt{j(j+1)}.$$
Para $j = 2$, $\langle 2 \| J \| 2 \rangle = \sqrt{6}$. Agora, para qualquer outro operador vetorial $\mathbf{V}$ (como o momento magnético $\boldsymbol{\mu}$), o **teorema da projeção** fornece imediatamente $\langle j, m | V_z | j, m \rangle = \frac{\langle j \| V \| j \rangle}{\sqrt{j(j+1)}} m$: se $\langle 2, 2 | V_z | 2, 2 \rangle = 10$, então $\langle 2, 1 | V_z | 2, 1 \rangle = 5$ e $\langle 2, -2 | V_z | 2, -2 \rangle = -10$ sem nenhuma integral adicional! Para uma transição de quadrupolo elétrico de posto 2 de $j = 1$ para $j' = 4$, o intervalo triangular é $[|1-2|, 1+2] = [1, 3]$, então $j' = 4$ é estritamente proibido ($\text{elemento de matriz} = 0$).

## Contraexemplo

A fatoração em um único escalar falha para grupos cujas decomposições de produto tensorial **não são livres de multiplicidade**, como $\mathrm{SU}(3)$. Em $\mathrm{SU}(3)$, o produto tensorial de dois octetos adjuntos se decompõe como $\mathbf{8} \otimes \mathbf{8} = \mathbf{1} \oplus \mathbf{8}_s \oplus \mathbf{8}_a \oplus \mathbf{10} \oplus \overline{\mathbf{10}} \oplus \mathbf{27}$, onde o octeto $\mathbf{8}$ aparece com **multiplicidade 2**! Consequentemente, elementos de matriz de um operador tensorial octeto entre estados de bárions octeto exigem *dois* elementos de matriz reduzidos independentes (os acoplamentos simétrico $D$ e antissimétrico $F$), não um. Da mesma forma, abandonar a irredutibilidade de $T^{(k)}$ (por exemplo, misturando um escalar de posto 0 e um tensor de posto 2 em um tensor cartesiano bruto $3 \times 3$ $A_{ij}$) quebra as regras de seleção.

### Erro comum

Estudantes às vezes aplicam a regra de seleção de Wigner-Eckart $j' = j$ a uma transição de dipolo de posto 1 entre $j = 0$ e $j' = 0$. Como $|0 - 1| = 1 > 0$, o alvo $j' = 0$ está estritamente abaixo do limite inferior $|j - k| = 1$ e $0 \to 0$ é **proibido** pela desigualdade triangular! Verificar apenas $j' \le j + k$ e esquecer o limite inferior $j' \ge |j - k|$ deixa passar transições de dipolo $0 \to 0$ proibidas.

## Conceitos relacionados

Esta aula se baseia em Cobertura dupla SU(2) de SO(3) e representações espinoriais e em Adição de momento angular e séries de Clebsch-Gordan. Ela governa regras de seleção espectroscópicas em física atômica, nuclear e de partículas.
