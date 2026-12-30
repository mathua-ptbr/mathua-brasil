# Estatística de Bose-Einstein e limites do potencial químico

Diferentemente dos férmions, os bósons indistinguíveis preferem se aglomerar no mesmo estado quântico. Essa atração estatística aparece diretamente no sinal de menos da **distribuição de Bose-Einstein** $n_{\text{BE}}(\varepsilon) = [e^{\beta(\varepsilon - \mu)} - 1]^{-1}$. Manter toda ocupação orbital não negativa impõe um limite superior inabalável ao potencial químico: $\mu$ nunca pode exceder a menor energia de partícula única $\varepsilon_0$. Quando um gás de bósons conservados esfria até que $\mu$ se prenda firmemente contra $\varepsilon_0$, os estados excitados saturam e começa a condensação macroscópica.

## Ocupação de Bose-Einstein e limite do potencial químico

Para bósons não interagentes com energia do estado fundamental $\varepsilon_0 = 0$ e fugacidade $z = e^{\beta\mu}$, a ocupação média do orbital de energia $\varepsilon \ge 0$ é
$$n_{\text{BE}}(\varepsilon) = \frac{1}{e^{\beta(\varepsilon - \mu)} - 1} = \frac{1}{z^{-1} e^{\beta\varepsilon} - 1}, \qquad \mu < 0 \iff 0 < z < 1.$$
Para o estado fundamental ($\varepsilon = 0$), $N_0 = \frac{z}{1 - z}$, que se inverte de forma limpa para $z = \frac{N_0}{N_0 + 1}$ e $\mu = -k_B T \ln(1 + 1/N_0) \approx -k_B T / N_0$ quando $N_0 \gg 1$.

## Amplificação de baixa energia e modos térmicos tipo fônon

Quando $\beta(\varepsilon - \mu) \ll 1$, expandir $e^x - 1 \approx x$ dá $n_{\text{BE}}(\varepsilon) \approx \frac{k_B T}{\varepsilon - \mu} \gg 1$. Para bósons não conservados, como fótons ou fônons, o número de partículas se ajusta livremente para minimizar a energia livre de Helmholtz, fixando $\mu = 0$ identicamente e produzindo a **distribuição de Planck** $n(\omega) = [e^{\hbar\omega/(k_B T)} - 1]^{-1}$.

## Limiar de degenerescência quântica n lambda_T^3

Integrar $g(\varepsilon) n_{\text{BE}}(\varepsilon)$ sobre todos os estados excitados em 3D ($g_s = 1$) dá
$$n_{\text{exc}}\,\lambda_T^3 = g_{3/2}(z) = \sum_{k=1}^\infty \frac{z^k}{k^{3/2}}, \qquad g_{3/2}(1) = \zeta(3/2) \approx 2.612.$$
Para $n\lambda_T^3 \ll 1$, $z \approx n\lambda_T^3 \ll 1$ e o gás é clássico; uma vez que $n\lambda_T^3$ atinge 2,612, os estados excitados saturam.

## Definição

A **ocupação de Bose-Einstein** $n_{\text{BE}}(\varepsilon) \ge 0$, a **fugacidade** $z = e^{\beta\mu} \in (0, 1]$ e a **densidade no espaço de fases** $n\lambda_T^3$ são adimensionais; o potencial químico $\mu \le \varepsilon_0$ tem unidade SI $\text{J}$.

## Dedução

No ensemble grande canônico, a soma de orbital único $\Xi_s = \sum_{n=0}^\infty e^{-n\beta(\varepsilon_s - \mu)}$ converge se e somente se $e^{-\beta(\varepsilon_s - \mu)} < 1$, o que impõe $\mu < \varepsilon_s$ para todo orbital, logo $\mu < \varepsilon_0$. Derivar $\ln \Xi_s = -\ln[1 - e^{-\beta(\varepsilon_s - \mu)}]$ em relação a $\beta\mu$ fornece $n_{\text{BE}}(\varepsilon_s) = [e^{\beta(\varepsilon_s - \mu)} - 1]^{-1}$. Substituir $\sum_{s \neq 0}$ por $\int_0^\infty g(\varepsilon) n_{\text{BE}}(\varepsilon)\,d\varepsilon$ com $g(\varepsilon) = \frac{V}{4\pi^2}(2m/\hbar^2)^{3/2}\varepsilon^{1/2}$ e trocar $x = \beta\varepsilon$ dá
$$n_{\text{exc}} = \frac{2}{\sqrt{\pi}\lambda_T^3}\int_0^\infty \frac{x^{1/2}\,dx}{z^{-1}e^x - 1} = \frac{1}{\lambda_T^3}g_{3/2}(z).$$

## Exemplo resolvido

Primeiro, um modo bosônico com $\mu = 0$ (fônon ou fóton) tem $\beta \varepsilon = \ln 3$. Encontre sua ocupação média $n_{\text{BE}}$. Segundo, se um gás de Bose tem ocupação do estado fundamental $N_0 = 999$, encontre sua fugacidade $z$ e a razão $-\mu / (k_B T)$.

Para o modo com $\mu = 0$:
$$n_{\text{BE}} = \frac{1}{e^{\ln 3} - 1} = \frac{1}{3 - 1} = 0,50.$$
Para o estado fundamental com $N_0 = 999$:
$$z = \frac{N_0}{N_0 + 1} = \frac{999}{1000} = 0,999, \qquad -\frac{\mu}{k_B T} = -\ln(0,999) \approx 0,00100.$$
Verificação dimensional: $n_{\text{BE}}$, $z$ e $-\mu/(k_B T)$ são adimensionais e $\mu < 0$ respeita o limite bosônico.

## Casos limites e validade

Quando $z \to 0$ ($T \to \infty$ ou $n \to 0$), $g_{3/2}(z) \approx z$, recuperando $z = n\lambda_T^3$ e o gás ideal clássico. Quando $z \to 1^-$ em 3D, $g_{3/2}(z)$ permanece finito em 2,612, enquanto em 1D e 2D a integral diverge quando $z \to 1^-$, de modo que um gás de Bose ideal uniforme não exibe condensação de Bose-Einstein a temperatura finita em 1D ou 2D.

### Erro comum

Definir $\mu = 0$ para bósons massivos *conservados* (como átomos de rubídio ou hélio-4) em todas as temperaturas os confunde com fótons. Bósons massivos têm $\mu < 0$ acima de $T_c$ e se aproximam de $\mu \to 0^-$ apenas em $T_c$ e abaixo dele.

## Conceitos relacionados

Esta aula se baseia em Bósons e férmions indistinguíveis em ensembles grande canônicos. Ela leva diretamente à condensação de Bose-Einstein e ao gás de fótons e radiação de corpo negro de Planck.
