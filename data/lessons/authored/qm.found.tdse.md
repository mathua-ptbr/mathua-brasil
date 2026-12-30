# Equação de Schrödinger dependente do tempo

Enquanto a segunda lei de Newton evolui trajetórias clássicas $(x(t), p(t))$, a equação de Schrödinger dependente do tempo (ESDT) governa a evolução determinística contínua da função de onda quântica $\psi(x,t)$. Erwin Schrödinger construiu essa EDP de primeira ordem no tempo e segunda ordem no espaço em 1926, associando $E = \hbar\omega$ e $p = \hbar k$ à energia não relativística $E = p^2/(2m) + V(x)$. Sua linearidade e a unidade imaginária explícita $i$ permitem a interferência de ondas, conservando estritamente a probabilidade total $\int |\psi(x,t)|^2\,\mathrm{d}x = 1$ em todo instante.

## Estrutura da equação de Schrödinger dependente do tempo

Para massa $m$ em um potencial real $V(x,t)$, a ESDT unidimensional é $i\hbar\,\partial\psi/\partial t = [-\frac{\hbar^2}{2m}\partial^2/\partial x^2 + V(x,t)]\psi = \hat{H}\psi$. Por ser de primeira ordem no tempo, especificar apenas $\psi(x,0)$ determina $\psi(x,t)$ de forma única para todo $t$.

## Evolução temporal de superposições de energia

Para $V(x)$ independente do tempo, com autoestados $\hat{H}\psi_n = E_n\psi_n$, um estado inicial $\psi(x,0) = \sum_n c_n \psi_n(x)$ evolui como $\psi(x,t) = \sum_n c_n \psi_n(x) e^{-i E_n t/\hbar}$. Os pesos de energia $|c_n|^2$ permanecem constantes, enquanto os termos cruzados em $|\psi(x,t)|^2$ oscilam nas frequências de Bohr $\omega_{mn} = |E_m - E_n|/\hbar$.

## Unitariedade e conservação da norma

A hermiticidade de $\hat{H}$ para $V(x,t)$ real garante $\frac{\mathrm{d}}{\mathrm{d}t}\int |\psi(x,t)|^2\,\mathrm{d}x = 0$: uma vez normalizada em $t = 0$, a função de onda permanece normalizada para sempre.

## Definição

Para $x \in \mathbb{R}$ ($\mathrm{m}$), $t \in \mathbb{R}$ ($\mathrm{s}$), massa $m > 0$ ($\mathrm{kg}$) e potencial real $V(x,t)$ ($\mathrm{J}$ ou $\mathrm{eV}$), a ESDT unidimensional (cada termo em $\mathrm{J\cdot m^{-1/2}}$) é
$$i\hbar\frac{\partial\psi}{\partial t} = -\frac{\hbar^2}{2m}\frac{\partial^2\psi}{\partial x^2} + V(x,t)\psi = \hat{H}\psi.$$
Para $\hat{H}$ estático, com autoestados $\psi_n$ de energia $E_n$:
$$\psi(x,t) = \sum_n c_n \psi_n(x) e^{-i E_n t/\hbar}, \qquad \omega_{mn} = \frac{|E_m - E_n|}{\hbar}, \qquad T_{mn} = \frac{2\pi\hbar}{|E_m - E_n|}.$$

## Dedução

Para uma onda plana livre $\psi = A e^{i(kx - \omega t)}$ que obedece a $E = \hbar\omega = p^2/(2m)$ e $p = \hbar k$, temos $i\hbar\,\partial_t\psi = E\psi$ e $-\frac{\hbar^2}{2m}\partial_x^2\psi = \frac{p^2}{2m}\psi$; somando $V(x,t)\psi$, obtém-se $i\hbar\,\partial_t\psi = \hat{H}\psi$. Substituindo a ESDT e seu conjugado em $\frac{\mathrm{d}}{\mathrm{d}t}\int|\psi|^2\,\mathrm{d}x$, o termo real $V\psi^*\psi$ se cancela e resta $\frac{i\hbar}{2m}[\psi^*\psi_x - \psi\psi_x^*]_{-\infty}^\infty = 0$ para estados normalizáveis.

## Exemplo resolvido

Em $t = 0$, $\psi(x,0) = \frac{1}{\sqrt{2}}[\psi_1(x) + \psi_2(x)]$ com $E_1 = 1,50\,\mathrm{eV}$ e $E_2 = 4,79\,\mathrm{eV}$. Usando $\hbar = 6,58 \times 10^{-16}\,\mathrm{eV\cdot s}$, determine $\omega_{21}$ e o período de revival $T_{21}$.

1. Separação: $\Delta E = 4,79 - 1,50 = 3,29\,\mathrm{eV}$.
2. Frequência angular: $\omega_{21} = \Delta E/\hbar = 3,29/(6,58 \times 10^{-16}) = 5,00 \times 10^{15}\,\mathrm{rad/s}$. Verificação de unidades: $\mathrm{eV}/(\mathrm{eV\cdot s}) = \mathrm{s^{-1}}$.
3. Período de revival: $T_{21} = 2\pi/\omega_{21} \approx 1,26 \times 10^{-15}\,\mathrm{s} = 1,26\,\mathrm{fs}$.

## Casos limites e validade

Para um único autoestado ($c_n = \delta_{nk}$), $|\psi(x,t)|^2 = |\psi_k(x)|^2$ é estático. Quando $\hbar \to 0$, escrevendo $\psi = \sqrt{\rho}e^{iS/\hbar}$, a ESDT se reduz à equação clássica de Hamilton-Jacobi. A ESDT é não relativística ($v \ll c$); spinores relativísticos obedecem à equação de Dirac.

### Erro comum

Um erro frequente é atribuir uma única fase $e^{-i\langle E\rangle t/\hbar}$ a toda a superposição ou inverter o sinal para $e^{+iEt/\hbar}$. Cada autoestado deve carregar sua própria fase negativa $e^{-i E_n t/\hbar}$ para que a interferência dos termos cruzados evolua corretamente.

## Conceitos relacionados

Esta aula se apoia em Funções de onda e a interpretação probabilística de Born, Equação do calor e separação de variáveis e Forma exponencial dos números complexos (fórmula de Euler). Ela conduz a Estados estacionários e a equação de Schrödinger independente do tempo, Corrente de probabilidade e conservação local, Evolução temporal unitária e representação de Heisenberg e Equação de Dirac, spinores e antipartículas.
