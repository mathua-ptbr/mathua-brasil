# Axiomas de Dirac-von Neumann do espaço de Hilbert da mecânica quântica

A mecânica clássica representa estados como pontos em uma variedade simplética e observáveis como funções suaves, deixando a probabilidade puramente epistêmica. A mecânica quântica substitui o espaço de fase por um espaço de Hilbert complexo separável $\mathcal{H}$, no qual estados puros são raios unitários, estados mistos gerais são operadores densidade positivos de classe traço e observáveis físicos são operadores lineares autoadjuntos (não meramente simétricos). Esse arcabouço axiomático, estabelecido por Dirac e tornado rigoroso por von Neumann, garante resultados de medição reais, probabilidades de Born normalizadas e dinâmica unitária bem posta por meio do teorema espectral.

## Raios puros, operadores densidade e espaço de estados convexo

Um estado quântico puro é um subespaço unidimensional (raio) $[\psi] = \{c\psi : c \in \mathbb{C}\setminus\{0\}\}$ representado por qualquer vetor unitário $\psi \in \mathcal{H}$ com $\|\psi\| = 1$ (produto interno $\langle \phi, \psi \rangle$ linear na segunda entrada, convenção da física). Equivalentemente, $[\psi]$ corresponde de modo único à projeção ortogonal de posto um $P_\psi = |\psi\rangle\langle\psi|$. De modo mais geral, uma mistura estatística de estados quânticos é descrita por um **operador densidade** $\rho \in \mathcal{B}(\mathcal{H})$ que satisfaz $\rho = \rho^{*}$, $\rho \ge 0$ e $\operatorname{Tr}(\rho) = 1$. A pureza $\operatorname{Tr}(\rho^2) \in (0, 1]$ distingue estados puros ($\operatorname{Tr}(\rho^2) = 1$) de estados mistos ($\operatorname{Tr}(\rho^2) < 1$).

## Observáveis autoadjuntos e medidas espectrais

Todo observável físico corresponde a um operador autoadjunto densamente definido $A \colon \mathcal{D}(A) \subset \mathcal{H} \to \mathcal{H}$ com $A = A^{*}$. Pelo teorema espectral, $A$ admite uma única medida a valores de projeção (PVM) $E_A$ sobre os subconjuntos de Borel $\mathcal{B}(\mathbb{R})$ tal que $A = \int_{\mathbb{R}} \lambda\,dE_A(\lambda)$. Observáveis ilimitados como a posição $Q$ e o momento $P = -i\hbar\frac{d}{dx}$ não podem ser definidos em todo o $L^2(\mathbb{R})$ pelo teorema de Hellinger-Toeplitz, de modo que especificar o domínio $\mathcal{D}(A)$ faz parte do próprio observável.

## Regra de Born, valores esperados e cotas de incerteza

Quando um sistema no estado $\rho$ é submetido a uma medição do observável $A$, a probabilidade de encontrar um resultado em um conjunto de Borel $\Delta \subset \mathbb{R}$ é $\mathbb{P}_\rho(A \in \Delta) = \operatorname{Tr}(\rho E_A(\Delta))$. Para um estado puro $\psi \in \mathcal{D}(A)$, o valor esperado é $\langle A \rangle_\psi = \langle \psi, A\psi \rangle$ e a variância é $(\Delta_\psi A)^2 = \|(A - \langle A \rangle_\psi)\psi\|^2$. Operadores autoadjuntos que não comutam obedecem à relação de incerteza de Robertson $\Delta_\psi A\,\Delta_\psi B \ge \frac{1}{2}|\langle \psi, [A, B]\psi \rangle|$ em seu domínio invariante comum.

## Definição

Na **formulação de Dirac-von Neumann**, um sistema quântico é especificado por um espaço de Hilbert complexo separável $\mathcal{H}$ juntamente com:
1. **Estados**: operadores positivos de classe traço $\rho \in \mathcal{S}_1(\mathcal{H})$ com $\rho \ge 0$ e $\operatorname{Tr}(\rho) = 1$ (estados puros satisfazem $\rho^2 = \rho$).
2. **Observáveis**: operadores autoadjuntos densamente definidos $A = A^{*}$ em $\mathcal{D}(A) \subset \mathcal{H}$ com medida espectral $E_A$.
3. **Lei de probabilidade de Born**: $\mathbb{P}_\rho(A \in \Delta) = \operatorname{Tr}(\rho E_A(\Delta))$ para todo conjunto de Borel $\Delta \subset \mathbb{R}$.

## Teorema

**Relação de incerteza de Robertson.** Sejam $A$ e $B$ operadores autoadjuntos em $\mathcal{H}$ e seja $\psi \in \mathcal{D}(AB) \cap \mathcal{D}(BA)$ um vetor unitário ($\|\psi\| = 1$). Então
$$\Delta_\psi A \cdot \Delta_\psi B \ge \frac{1}{2}\bigl|\langle \psi, [A, B]\psi \rangle\bigr|.$$

## Demonstração

Defina os operadores autoadjuntos deslocados $\tilde{A} = A - \langle A \rangle_\psi I$ e $\tilde{B} = B - \langle B \rangle_\psi I$. Observe que $[\tilde{A}, \tilde{B}] = [A, B]$, $\|\tilde{A}\psi\| = \Delta_\psi A$ e $\|\tilde{B}\psi\| = \Delta_\psi B$. Pela desigualdade de Cauchy-Schwarz em $\mathcal{H}$,
$$\Delta_\psi A \cdot \Delta_\psi B = \|\tilde{A}\psi\|\,\|\tilde{B}\psi\| \ge \bigl|\langle \tilde{A}\psi, \tilde{B}\psi \rangle\bigr|.$$
Decomponha o escalar complexo $z = \langle \tilde{A}\psi, \tilde{B}\psi \rangle = \langle \psi, \tilde{A}\tilde{B}\psi \rangle$ em suas partes real e imaginária usando $\tilde{A}\tilde{B} = \frac{1}{2}\{\tilde{A}, \tilde{B}\} + \frac{1}{2}[\tilde{A}, \tilde{B}]$:
$$\operatorname{Re}(z) = \frac{1}{2}\langle \psi, \{\tilde{A}, \tilde{B}\}\psi \rangle, \qquad \operatorname{Im}(z) = \frac{1}{2i}\langle \psi, [\tilde{A}, \tilde{B}]\psi \rangle.$$
Como $|z|^2 = (\operatorname{Re} z)^2 + (\operatorname{Im} z)^2 \ge (\operatorname{Im} z)^2$, extraindo as raízes quadradas obtemos
$$\Delta_\psi A \cdot \Delta_\psi B \ge |z| \ge |\operatorname{Im} z| = \frac{1}{2}\bigl|\langle \psi, [A, B]\psi \rangle\bigr|.$$

## Exemplo resolvido

Considere um sistema de dois níveis em $\mathcal{H} = \mathbb{C}^2$ com matriz densidade $\rho = \begin{pmatrix} 0,7 & 0,2 \\ 0,2 & 0,3 \end{pmatrix}$ e observável $A = \sigma_z = \operatorname{diag}(1, -1)$. Primeiro verifique que $\rho$ é um estado válido: $\rho = \rho^{*}$, $\operatorname{Tr}(\rho) = 0,7 + 0,3 = 1$ e $\det(\rho) = 0,21 - 0,04 = 0,17 > 0$, logo ambos os autovalores são positivos. Sua pureza é
$$\operatorname{Tr}(\rho^2) = 0,7^2 + 0,3^2 + 2(0,2)^2 = 0,49 + 0,09 + 0,08 = 0,66 < 1,$$
confirmando um estado misto. Pela regra de Born, $\mathbb{P}_\rho(\sigma_z = +1) = \rho_{11} = 0,7$ e $\langle \sigma_z \rangle_\rho = \operatorname{Tr}(\rho\sigma_z) = 0,7 - 0,3 = 0,4$.

## Contraexemplo

Se o axioma de autoadjunção $A = A^{*}$ for enfraquecido para mera simetria ($\langle \phi, A\psi \rangle = \langle A\phi, \psi \rangle$), o teorema espectral e a medida de probabilidade de Born falham. Em $\mathcal{H} = L^2(0, \infty)$, seja $P = -i\frac{d}{dx}$ em $\mathcal{D}(P) = \{\psi \in H^1(0, \infty) : \psi(0) = 0\}$. A integração por partes mostra que $P$ é fechado e simétrico, mas $P^{*} = -i\frac{d}{dx}$ em todo o $H^1(0, \infty)$ tem autovalor $-i$ com autofunção $\psi(x) = e^{-x} \in L^2(0, \infty)$. Consequentemente, $P$ não admite medida espectral a valores de projeção em $\mathbb{R}$ e não pode gerar um grupo unitário de translação na semirreta.

### Erro comum

Os estudantes frequentemente igualam "hermitiano" (simétrico em um domínio denso) a "autoadjunto" e ignoram os domínios dos operadores. Para operadores limitados em $\mathcal{H}$ os dois coincidem, enquanto para operadores diferenciais ilimitados como o momento ou a energia cinética em intervalos limitados ou semirretas, as condições de contorno determinam o domínio e controlam se o operador tem ou não projeções espectrais reais.

## Conceitos relacionados

Esta aula se baseia em Operadores autoadjuntos e operadores hermitianos e medição espectral. Ela fornece a base para Extensões simétricas e índices de deficiência de von Neumann e o teorema de Wigner sobre transformações de simetria.
