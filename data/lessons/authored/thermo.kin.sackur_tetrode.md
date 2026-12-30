# Função de partição do gás ideal clássico e paradoxo de Gibbs

Calcular a função de partição de um gás ideal monoatômico clássico parece direto até que se verifique a extensividade: tratar $N$ átomos idênticos como distinguíveis dá $Z_N = Z_1^N$, o que prevê falsamente um salto positivo de entropia de $2Nk_B \ln 2$ quando uma partição entre duas câmaras do *mesmo* gás é removida — o **paradoxo de Gibbs**. Dividir $Z_1^N$ por $N!$ para refletir a indistinguibilidade quântica restaura a extensividade e fornece a célebre **equação de Sackur-Tetrode** para a entropia absoluta do gás.

## Comprimento de onda térmico de de Broglie e concentração quântica

Integrar o fator de Boltzmann de uma partícula no espaço de fase em unidades de $h^3$ fornece $Z_1 = V / \lambda_T^3 = V n_Q$, onde o **comprimento de onda térmico de de Broglie** $\lambda_T$ e a **concentração quântica** $n_Q$ são
$$\lambda_T = \frac{h}{\sqrt{2\pi m k_B T}}, \qquad n_Q = \frac{1}{\lambda_T^3} = \left(\frac{2\pi m k_B T}{h^2}\right)^{3/2}.$$
O gás se comporta classicamente sempre que $n_{\text{num}} \lambda_T^3 \ll 1$ (o espaçamento entre partículas excede em muito $\lambda_T$).

## Fator $1/N!$ de indistinguibilidade e resolução do paradoxo de Gibbs

Como permutar $N$ átomos idênticos deixa o estado quântico inalterado (e a ocupação múltipla de um único estado é desprezível quando $n_{\text{num}}\lambda_T^3 \ll 1$), a função de partição canônica de $N$ partículas é
$$Z_N = \frac{Z_1^N}{N!} = \frac{1}{N!}\left(\frac{V}{\lambda_T^3}\right)^N.$$
Com $1/N!$, a fórmula de Stirling transforma $V^N/N!$ em $(e V / N)^N$, fazendo $S$ depender apenas da grandeza intensiva $V/N$ e dando $\Delta S_{\text{mix}} = 0$ para gases idênticos.

## Entropia de Sackur-Tetrode e escala com T, V e m

De $F = -k_B T \ln Z_N = -N k_B T [\ln(V/(N\lambda_T^3)) + 1]$, derivando obtém-se a **equação de Sackur-Tetrode** e o potencial químico:
$$S = N k_B \left[\ln\!\left(\frac{V}{N\lambda_T^3}\right) + \frac{5}{2}\right], \qquad \mu = k_B T \ln(n_{\text{num}}\lambda_T^3).$$

## Definição

O **comprimento de onda térmico de de Broglie** $\lambda_T$ tem unidade SI $\text{m}$, a **concentração quântica** $n_Q = \lambda_T^{-3}$ tem unidade $\text{m}^{-3}$, $h = 6,626 \times 10^{-34}\text{ J}\cdot\text{s}$ e a entropia absoluta $S$ tem unidade $\text{J/K}$.

## Dedução

Para um átomo livre de massa $m$ em um volume $V$, a função de partição semiclássica é
$$Z_1 = \frac{1}{h^3}\int_V d^3r \int_{\mathbb{R}^3} e^{-p^2/(2m k_B T)}\,d^3p = \frac{V}{h^3}\left(\sqrt{2\pi m k_B T}\right)^3 = \frac{V}{\lambda_T^3}.$$
Dividindo $Z_1^N$ por $N!$ e aplicando a fórmula de Stirling $\ln(N!) \approx N\ln N - N$, obtém-se
$$\ln Z_N = N\ln\!\left(\frac{V}{\lambda_T^3}\right) - N\ln N + N = N\left[\ln\!\left(\frac{V}{N\lambda_T^3}\right) + 1\right].$$
Como $F = -k_B T \ln Z_N$ e $\lambda_T^{-3} \propto T^{3/2}$, tomar $S = -(\partial F/\partial T)_{V,N}$ acrescenta $\frac{3}{2}N k_B$ a $N k_B[\ln(V/(N\lambda_T^3)) + 1]$, resultando em $S = N k_B[\ln(V/(N\lambda_T^3)) + \frac{5}{2}]$.

## Exemplo resolvido

Um gás ideal monoatômico tem $n_{\text{num}} \lambda_T^3 = e^{-15}$ (logo $V/(N\lambda_T^3) = e^{15}$). Calcule sua entropia molar adimensional $S/(nR)$ e seu potencial químico adimensional $\mu/(k_B T)$.

Substitua $V/(N\lambda_T^3) = e^{15}$ na fórmula de Sackur-Tetrode:
$$\frac{S}{nR} = \frac{S}{N k_B} = \ln(e^{15}) + \frac{5}{2} = 15 + 2,5 = 17,5.$$
Usando $R = 8,314\text{ J/(mol}\cdot\text{K)}$, $S_m = 17,5 \times 8,314 = 145,5\text{ J/(mol}\cdot\text{K)}$. O potencial químico é
$$\frac{\mu}{k_B T} = \ln(n_{\text{num}}\lambda_T^3) = \ln(e^{-15}) = -15,0.$$
Verificação dimensional: $V/(N\lambda_T^3)$ é adimensional, e $\mu < 0$ confirma o regime clássico diluído.

## Casos limites e validade

Quando $T \to \infty$ ou $V/N \to \infty$, $n_{\text{num}}\lambda_T^3 \to 0$, então $S > 0$ cresce logaritmicamente e $\mu \to -\infty$. Quando $T \to 0$ com densidade fixa, $V/(N\lambda_T^3) \propto T^{3/2} \to 0$, fazendo a entropia de Sackur-Tetrode se tornar negativa de forma não física quando $n_{\text{num}}\lambda_T^3 \gtrsim e^{5/2}$ — sinalizando o início exato da degenerescência quântica, em que as estatísticas de Fermi-Dirac ou Bose-Einstein substituem $Z_1^N/N!$.

### Erro comum

Tratar $N!$ como um artifício clássico ad hoc, em vez de uma consequência do limite diluído da simetria de troca quântica, leva a confusão quando $n_{\text{num}}\lambda_T^3 \sim 1$. Mesmo com $1/N!$, a fórmula clássica deixa de valer assim que os pacotes de onda se sobrepõem.

## Conceitos relacionados

Esta aula se baseia em Função de partição canônica e energia livre e em Microestados, multiplicidade e entropia de Boltzmann.
