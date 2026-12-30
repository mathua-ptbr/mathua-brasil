# Funções de onda e a interpretação probabilística de Born

Qual grandeza física oscila em uma onda de matéria quântica? Max Born resolveu essa questão em 1926 ao interpretar a função de onda complexa $\psi(x,t)$ como uma amplitude de probabilidade, e não como uma densidade de massa ou carga espalhada: seu módulo ao quadrado $|\psi(x,t)|^2 = \psi^*(x,t)\psi(x,t)$ é igual à densidade de probabilidade de detectar a partícula na posição $x$ e no tempo $t$. Experimentos de dupla fenda com um único elétron confirmam isso diretamente, à medida que impactos pontuais individuais gradualmente compõem a distribuição contínua de franjas de interferência prevista por $|\psi|^2$.

## Normalização de funções de onda contínuas

Como uma partícula ligada existe em algum lugar ao ser detectada, todo estado físico em $L^2(\mathbb{R})$ deve satisfazer $\int_{-\infty}^\infty |\psi(x,t)|^2\,\mathrm{d}x = 1$. Multiplicar $\psi$ por uma fase global constante $e^{i\gamma}$ ($\gamma \in \mathbb{R}$) deixa $|\psi|^2$ e todas as probabilidades observáveis invariantes.

## Probabilidades de detecção em intervalos

A probabilidade de detecção dentro de um intervalo $[a, b]$ é $P(a \le x \le b) = \int_a^b |\psi(x,t)|^2\,\mathrm{d}x$. Para uma largura de detector muito pequena $\Delta x$ centrada em $x_0$, $P \approx |\psi(x_0, t)|^2\Delta x$, enquanto a probabilidade em um ponto exato é zero.

## Expansão em base discreta e regra de Born

Expandir um estado normalizado $|\psi\rangle = \sum_n c_n |\phi_n\rangle$ em uma base ortonormal de autovetores $\{|\phi_n\rangle\}$ fornece a probabilidade do resultado $P_n = |c_n|^2$ com $\sum_n |c_n|^2 = 1$. Fases relativas entre diferentes $c_n$ produzem interferência ao se medirem observáveis incompatíveis.

## Definição

Em 1D, $\psi(x,t) \in L^2(\mathbb{R})$ tem unidade SI $\mathrm{m^{-1/2}}$ (dimensão $L^{-1/2}$), de modo que a densidade de probabilidade $\rho(x,t) = |\psi(x,t)|^2$ tem unidade $\mathrm{m^{-1}}$ (em 3D, $\psi$ tem unidade $\mathrm{m^{-3/2}}$ e $|\psi|^2$ tem unidade $\mathrm{m^{-3}}$). A regra de Born afirma que
$$\int_{-\infty}^\infty |\psi(x,t)|^2\,\mathrm{d}x = 1, \qquad P(a \le x \le b) = \int_a^b |\psi(x,t)|^2\,\mathrm{d}x \in [0, 1], \qquad P_n = |c_n|^2.$$

## Dedução

Dada $\tilde{\psi}(x) = A f(x)$ não normalizada, com integral finita $I = \int_{-\infty}^\infty |f(x)|^2\,\mathrm{d}x > 0$, impor $\int |A f(x)|^2\,\mathrm{d}x = |A|^2 I = 1$ fixa $|A| = I^{-1/2}$ (convencionalmente real positivo $A = I^{-1/2}$). Para uma superposição $\psi = \sum_n c_n \phi_n$ de estados ortonormais ($\int \phi_m^*\phi_n\,\mathrm{d}x = \delta_{mn}$):
$$1 = \int |\psi|^2\,\mathrm{d}x = \sum_{m,n} c_m^* c_n \int \phi_m^*\phi_n\,\mathrm{d}x = \sum_{m,n} c_m^* c_n \delta_{mn} = \sum_n |c_n|^2,$$
confirmando que $\{|c_n|^2\}$ forma uma distribuição de probabilidade discreta normalizada válida.

## Exemplo resolvido

Considere $\psi(x) = A(1 - |x|/L)$ em $[-L, L]$ (0 fora) com $L = 6\,\mathrm{nm}$. Encontre $A$ e $P(|x| \le L/2)$.

1. Normalização por simetria par:
$$1 = 2 A^2\int_0^L\left(1 - \frac{x}{L}\right)^2\mathrm{d}x = \frac{2}{3}A^2 L \implies A = \sqrt{\frac{3}{2L}} = \sqrt{\frac{3}{12\,\mathrm{nm}}} = 0{,}50\,\mathrm{nm^{-1/2}}.$$
Verificação de unidade: $A^2 L$ é adimensional.
2. Probabilidade da metade central:
$$P\left(|x| \le \frac{L}{2}\right) = 2 A^2\int_0^{L/2}\left(1 - \frac{x}{L}\right)^2\mathrm{d}x = 1 - \left(\frac{1}{2}\right)^3 = \frac{7}{8} = 0{,}875.$$

## Casos limites e validade

Quando $[a, b] \to (-\infty, \infty)$, $P \to 1$; quando $b \to a$, $P \to 0$. Ondas planas infinitas $e^{ikx}$ não são de quadrado integrável e devem ser normalizadas por fluxo de probabilidade ou periodicidade em caixa. Em regimes relativísticos, nos quais o número de partículas varia, campos quânticos de múltiplas partículas substituem as funções de onda de uma única partícula.

### Erro comum

Um erro frequente é omitir a conjugação complexa, calculando $\psi^2$ em vez de $\psi^*\psi$ quando $\psi$ é complexa, ou integrar $\psi(x)$ em vez de $|\psi(x)|^2$ durante a normalização. Densidades de probabilidade devem ser sempre reais e não negativas.

## Conceitos relacionados

Esta aula se baseia em Pacotes de onda gaussianos e dispersão e Módulo de um número complexo. Ela leva diretamente à Equação de Schrödinger dependente do tempo.
