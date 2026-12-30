# Fônons e o modelo de Debye para sólidos

Einstein explicou por que a capacidade térmica dos sólidos cai abaixo do valor clássico de Dulong-Petit $3R$ em baixas temperaturas ao quantizar as vibrações atômicas, mas seu modelo de frequência única previa um decaimento exponencial que caía rápido demais em comparação com medições criogênicas. Peter Debye reconheceu que os átomos em um cristal vibram coletivamente como ondas acústicas acopladas — **fônons** — com frequências que se estendem continuamente até zero. Impor um corte abrupto para que o cristal contenha exatamente $3N$ modos vibracionais totais produz a célebre **lei $T^3$ de Debye** em baixas temperaturas e recupera $3R$ em altas temperaturas.

## Frequência de Debye e temperatura de Debye a partir da velocidade do som

Um cristal 3D de $N$ átomos em um volume $V$ tem 3 polarizações acústicas (1 longitudinal e 2 transversais) com velocidade do som efetiva $c_s$. Truncar a esfera de fônons em $k$ no corte $k_D$ de modo que o total de modos seja igual a $3N$ fornece
$$3\frac{V k_D^3}{6\pi^2} = 3N \implies k_D = \left(6\pi^2 \frac{N}{V}\right)^{1/3}, \qquad \omega_D = c_s k_D, \qquad \Theta_D = \frac{\hbar\omega_D}{k_B}.$$
Cristais rígidos e leves como o diamante têm $\Theta_D \approx 2200\text{ K}$ muito alto; o chumbo macio e pesado tem $\Theta_D \approx 105\text{ K}$.

## Lei $T^3$ de Debye para a capacidade térmica em baixas temperaturas

Em temperaturas criogênicas $T \ll \Theta_D$, apenas fônons acústicos de comprimento de onda longo são excitados, espelhando um gás de fótons com 3 polarizações e produzindo a **lei $T^3$ de Debye**:
$$C_V = \frac{12\pi^4}{5} n R \left(\frac{T}{\Theta_D}\right)^3 \approx 233{,}8\,nR\left(\frac{T}{\Theta_D}\right)^3, \qquad S = \frac{1}{3}C_V.$$

## Limite de Dulong-Petit em altas temperaturas e energia de ponto zero

Para $T \gg \Theta_D$, todos os $3N$ modos obedecem $k_B T \gg \hbar\omega$, recuperando $U \to 3nRT$ e $C_V \to 3nR$ (Dulong-Petit). Em $T = 0$, somar $\frac{1}{2}\hbar\omega$ sobre todos os $3N$ modos até $\omega_D$ fornece a **energia de ponto zero** da rede
$$U_{\text{zp}} = \frac{9}{8} N k_B \Theta_D.$$

## Definição

**Vetor de onda de Debye** $k_D$ ($\text{m}^{-1}$), **frequência de Debye** $\omega_D$ ($\text{rad/s}$), **temperatura de Debye** $\Theta_D = \hbar\omega_D/k_B$ ($\text{K}$), **velocidade do som** $c_s$ ($\text{m/s}$) e **capacidade térmica molar** $C_V$ ($\text{J/(mol}\cdot\text{K)}$).

## Dedução

Com 3 polarizações acústicas e $\omega = c_s k$, a densidade de estados de frequência dos fônons é $g(\omega) = 3V\omega^2/(2\pi^2 c_s^3) = 9N\omega^2/\omega_D^3$ para $0 \le \omega \le \omega_D$ (e 0 acima de $\omega_D$). A energia vibracional térmica é
$$U_{\text{th}} = \int_0^{\omega_D} \frac{\hbar\omega}{e^{\beta\hbar\omega} - 1}\frac{9N\omega^2}{\omega_D^3}\,d\omega = 9N k_B T \left(\frac{T}{\Theta_D}\right)^3 \int_0^{\Theta_D/T} \frac{x^3\,dx}{e^x - 1}.$$
Para $T \ll \Theta_D$, o limite superior se estende ao infinito, onde $\int_0^\infty x^3/(e^x - 1)\,dx = \pi^4/15$, fornecendo $U_{\text{th}} = \frac{3\pi^4}{5} N k_B T^4/\Theta_D^3$ e $C_V = \partial U_{\text{th}}/\partial T = \frac{12\pi^4}{5} N k_B (T/\Theta_D)^3$. Para $T \gg \Theta_D$, $x^3/(e^x - 1) \approx x^2$ integra-se a $\frac{1}{3}(\Theta_D/T)^3$, resultando em $U_{\text{th}} \to 3Nk_B T$ e $C_V \to 3Nk_B$.

## Exemplo resolvido

Um cristal isolante monoatômico tem temperatura de Debye $\Theta_D = 400\text{ K}$. Usando $\frac{12\pi^4}{5}R \approx 1944\text{ J/(mol}\cdot\text{K)}$, encontre sua capacidade térmica molar $C_V$ em $T = 20\text{ K}$ e determine a razão $C_V(40\text{ K})/C_V(20\text{ K})$.

Com $T/\Theta_D = 20/400 = 0{,}050$, $(T/\Theta_D)^3 = 1{,}25 \times 10^{-4}$:
$$C_V(20\text{ K}) = 1944 \times (1{,}25 \times 10^{-4}) = 0{,}243\text{ J/(mol}\cdot\text{K)}.$$
Dobrar a temperatura de $20\text{ K}$ para $40\text{ K}$ (ainda bem abaixo de $\Theta_D = 400\text{ K}$) multiplica $C_V$ por $2^3 = 8$, fornecendo $C_V(40\text{ K}) = 1{,}944\text{ J/(mol}\cdot\text{K)}$. Verificação dimensional: $T/\Theta_D$ é adimensional, restando $\text{J/(mol}\cdot\text{K)}$.

## Casos limites e validade

Quando $T \to 0$, $C_V \propto T^3$ satisfaz a terceira lei de forma limpa; em metais, a capacidade térmica eletrônica linear $\gamma_{\text{el}} T$ acaba superando o termo cúbico dos fônons abaixo de alguns kelvins ($C_V = \gamma_{\text{el}} T + \beta T^3$). Em temperaturas intermediárias $T \sim \Theta_D/5$, a curvatura real da dispersão e os ramos de fônons ópticos em células unitárias com múltiplos átomos causam desvios modestos em relação à curva de Debye de parâmetro único.

### Erro comum

Usar a fórmula $T^3$ de baixa temperatura próximo ou acima de $T \sim \Theta_D/3$ prevê $C_V$ excedendo o teto de Dulong-Petit $3R$ (em $T = \Theta_D$, $233{,}8 R \gg 3R$!). A fórmula $T^3$ é válida estritamente para $T \ll \Theta_D$ (tipicamente $T \lesssim \Theta_D / 10$).

## Conceitos relacionados

Esta aula se baseia em Gás de fótons e radiação de corpo negro de Planck e em Osciladores acoplados e modos normais.
