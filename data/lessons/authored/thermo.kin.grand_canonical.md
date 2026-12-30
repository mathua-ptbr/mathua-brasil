# Conjunto grande canônico e potencial grande canônico

Quando um sistema troca tanto calor *quanto* partículas com um reservatório grande à temperatura $T$ e potencial químico $\mu$ — como moléculas de gás adsorvendo em uma superfície catalisadora ou elétrons ocupando orbitais em um metal — o número de partículas $N$ flutua junto com a energia $E$. O **conjunto grande canônico** substitui $N$ fixo por $\mu$ fixo, removendo a difícil restrição global $\sum n_k = N$ e permitindo soluções exatas para gases quânticos de Fermi e de Bose.

## Fator de Gibbs e função de partição grande canônica Xi

Cada microestado com número de partículas $N$ e energia $E_i$ carrega o **fator de Gibbs** $e^{-\beta(E_i - \mu N)} = z^N e^{-\beta E_i}$, onde $z = e^{\beta\mu}$ é a **fugacidade** adimensional. Somando sobre todos os $N$ e todos os microestados de $N$ partículas, define-se a **função de partição grande canônica**:
$$\Xi(T, V, \mu) = \sum_{N=0}^\infty \sum_i e^{-\beta(E_i - \mu N)} = \sum_{N=0}^\infty z^N Z_N(T, V).$$

## Potencial grande canônico Omega_G e número médio de partículas

O **potencial grande canônico** (potencial de Landau) é $\Omega_G = -k_B T \ln \Xi = F - \mu\langle N \rangle = -PV$, com diferencial $d\Omega_G = -S\,dT - P\,dV - \langle N \rangle\,d\mu$. Portanto
$$\langle N \rangle = -\left(\frac{\partial \Omega_G}{\partial \mu}\right)_{T,V} = k_B T\left(\frac{\partial \ln \Xi}{\partial \mu}\right)_{T,V} = z\left(\frac{\partial \ln \Xi}{\partial z}\right)_{T,V}.$$
Para um único sítio de adsorção que comporta 0 ou 1 molécula de energia $\varepsilon$, $\Xi_1 = 1 + e^{-\beta(\varepsilon - \mu)}$ fornece a **isoterma de Langmuir** $\langle n \rangle = [e^{\beta(\varepsilon - \mu)} + 1]^{-1}$.

## Flutuações do número de partículas e compressibilidade isotérmica

Derivando $\langle N \rangle$ mais uma vez em relação a $\mu$, obtém-se a variância do número de partículas:
$$\sigma_N^2 = \langle N^2 \rangle - \langle N \rangle^2 = k_B T\left(\frac{\partial \langle N \rangle}{\partial \mu}\right)_{T,V} = \frac{\langle N \rangle^2}{V} k_B T \kappa_T.$$
Para um gás ideal clássico ($\kappa_T = 1/P$ e $P = \langle N \rangle k_B T/V$), $\sigma_N^2 = \langle N \rangle$ (flutuações de Poisson, $\sigma_N/\langle N \rangle = 1/\sqrt{\langle N \rangle}$).

## Definição

A **função de partição grande canônica** $\Xi$ e a **fugacidade** $z = e^{\beta\mu}$ são adimensionais; o **potencial grande canônico** $\Omega_G = -k_B T \ln \Xi = -PV$ tem unidade SI $\text{J}$; o potencial químico $\mu$ tem unidade $\text{J}$ por partícula.

## Dedução

Acopla-se o sistema $S$ a um reservatório enorme $R$ fixando $E_{\text{tot}} = E_S + E_R$ e $N_{\text{tot}} = N_S + N_R$. Expandindo a entropia do reservatório $S_R(E_{\text{tot}} - E_i, N_{\text{tot}} - N) \approx S_R(E_{\text{tot}}, N_{\text{tot}}) - \frac{E_i}{T} + \frac{\mu N}{T}$ obtém-se $P_{N,i} \propto \exp[-\beta(E_i - \mu N)]$, normalizada por $\Xi$. Derivando $\ln \Xi$ em relação a $\beta\mu$, obtém-se
$$\frac{\partial \ln \Xi}{\partial (\beta\mu)} = \frac{1}{\Xi}\sum_{N,i} N e^{-\beta(E_i - \mu N)} = \langle N \rangle,$$
e uma segunda derivada fornece $\langle N^2 \rangle - \langle N \rangle^2 = k_B T (\partial \langle N \rangle/\partial \mu)_{T,V}$. Por extensividade $G = \mu N$, logo $\Omega_G = U - TS - \mu N = G - PV - \mu N = -PV$.

## Exemplo resolvido

Um único sítio de ligação em uma proteína pode comportar 0 moléculas de oxigênio ($E = 0$) ou 1 molécula de oxigênio ($E = \varepsilon$). Se $\beta(\varepsilon - \mu) = -\ln 4$, calcule $\Xi_1$, a ocupação média do sítio $\langle n \rangle$ e a variância $\sigma_n^2$.

Aqui $e^{-\beta(\varepsilon - \mu)} = e^{\ln 4} = 4$, então
$$\Xi_1 = 1 + 4 = 5, \qquad \langle n \rangle = \frac{4}{1 + 4} = 0,80.$$
Como $n \in \{0, 1\}$, $n^2 = n$, logo $\langle n^2 \rangle = 0,80$ e
$$\sigma_n^2 = \langle n^2 \rangle - \langle n \rangle^2 = 0,80 - 0,64 = 0,16.$$
Verificação dimensional: $\Xi_1$, $\langle n \rangle$ e $\sigma_n^2$ são adimensionais e $\sigma_n^2 = \langle n \rangle(1 - \langle n \rangle) = 0,80 \times 0,20 = 0,16$ confirma a variância de Bernoulli.

## Casos limites e validade

Quando $\mu \to -\infty$ ($z \to 0$), os sítios se esvaziam ($\langle n \rangle \approx e^{-\beta(\varepsilon - \mu)} \ll 1$, limite clássico diluído). Próximo a um ponto crítico líquido-vapor, $\kappa_T \to \infty$ provoca flutuações macroscópicas de densidade ($\sigma_N^2 \gg \langle N \rangle$), produzindo opalescência crítica. Para sistemas homogêneos longe de pontos críticos, $\sigma_N/\langle N \rangle \sim N^{-1/2} \to 0$, garantindo equivalência com o conjunto canônico.

### Erro comum

Omitir o sinal de menos dentro do expoente de Gibbs $e^{-\beta(E - \mu N)}$ (escrevendo $e^{-\beta(E + \mu N)}$) prevê que aumentar o potencial químico *diminui* o número de partículas. Um $\mu$ maior deve tornar $N$ maior mais provável, exigindo $+\beta\mu N$.

## Conceitos relacionados

Esta aula se baseia em Função de partição canônica e energia livre e Potencial químico e equilíbrio difusivo. Ela prepara diretamente para Bósons e férmions indistinguíveis em conjuntos grande canônicos.
