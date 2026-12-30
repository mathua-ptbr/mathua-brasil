# Cavidades ressonantes eletromagnéticas e fator de qualidade

Fechar ambas as extremidades de um guia de onda metálico oco com paredes condutoras aprisiona ondas eletromagnéticas dentro de uma caixa selada, formando uma **cavidade ressonante**. Assim como uma corda de violão dedilhada vibra apenas em harmônicos discretos de onda estacionária, os campos eletromagnéticos dentro de uma cavidade existem apenas em frequências ressonantes discretas $f_{mnp}$, nas quais meios comprimentos de onda se encaixam perfeitamente ao longo das três dimensões internas. Como a condutividade finita das paredes drena lentamente a energia do campo por meio do aquecimento ôhmico na profundidade pelicular, toda cavidade real exibe um **fator de qualidade** $Q$ finito que governa a nitidez da ressonância, a largura de banda espectral e o tempo de decaimento da energia. Cavidades ressonantes servem como referências de frequência de precisão, fornos de micro-ondas, estágios de radiofrequência de aceleradores de partículas e ressonadores ópticos de laser.

## Frequências dos modos ressonantes de uma cavidade retangular

Dentro de uma caixa condutora retangular de dimensões internas $a \times b \times d$ preenchida com um meio sem perdas de velocidade de onda $v = c/n$, ondas estacionárias ao longo dos três eixos quantizam as componentes do vetor de onda em $k_x = m\pi/a$, $k_y = n\pi/b$ e $k_z = p\pi/d$, resultando nas frequências ressonantes
$$f_{mnp} = \frac{v}{2}\sqrt{\left(\frac{m}{a}\right)^2 + \left(\frac{n}{b}\right)^2 + \left(\frac{p}{d}\right)^2},$$
em que pelo menos dois dos inteiros não negativos $(m, n, p)$ devem ser não nulos (especificamente, $\text{TE}_{mnp}$ exige $p \ge 1$ e $m, n$ não ambos nulos; $\text{TM}_{mnp}$ exige $m \ge 1, n \ge 1, p \ge 0$).

## Fator de qualidade, energia armazenada e dissipação de potência

O **fator de qualidade** adimensional $Q$ mede a razão entre a energia eletromagnética $U$ armazenada dentro da cavidade e a energia dissipada por radiano de oscilação ($P_{\text{loss}}/\omega_0$):
$$Q = \omega_0 \frac{U}{P_{\text{loss}}} = 2\pi f_0 \frac{U}{P_{\text{loss}}}.$$
Como as perdas superficiais escalam com a profundidade pelicular $\delta$ e a área superficial $A_{\text{wall}}$, enquanto a energia armazenada escala com o volume da cavidade $\mathcal{V}$, as cavidades metálicas satisfazem a estimativa geométrica $Q \sim \mathcal{V}/(\delta A_{\text{wall}})$ — tipicamente $10^3\text{–}10^5$ para o cobre e até $10^{10}$ para cavidades supercondutoras de nióbio em aceleradores.

## Largura de banda da ressonância e tempo de decaimento da energia

No domínio do tempo, a energia da cavidade em decaimento livre obedece a $dU/dt = -P_{\text{loss}} = -(\omega_0/Q)U$, decaindo exponencialmente como $U(t) = U_0 e^{-t/\tau_E}$ com **tempo de decaimento da energia**
$$\tau_E = \frac{Q}{\omega_0} = \frac{Q}{2\pi f_0}.$$
No domínio da frequência (para cavidades de $Q$ alto, $Q \gg 1$), a **largura de banda** espectral de largura total à meia altura (FWHM) do pico lorentziano de potência ressonante é
$$\Delta f = \frac{f_0}{Q}, \qquad \Delta\omega = \frac{\omega_0}{Q} = \frac{1}{\tau_E}.$$

## Definição

Os índices de modo $(m, n, p)$ são inteiros não negativos que indexam os meios ciclos de onda estacionária ao longo de $(x, y, z)$. A frequência ressonante $f_{mnp}$ e a largura de banda FWHM $\Delta f$ têm unidade SI $\text{Hz}$; a energia armazenada $U$ tem unidade $\text{J}$; a potência média de dissipação nas paredes $P_{\text{loss}}$ tem unidade $\text{W}$; o tempo de decaimento da energia $\tau_E$ tem unidade $\text{s}$; o fator de qualidade $Q$ é adimensional. Observe que a amplitude do campo decai como $e^{-t/(2\tau_E)}$ (metade da velocidade da energia $U \propto E^2$).

## Dedução

Feche um guia de onda retangular de seção transversal $a \times b$ com placas condutoras em $z = 0$ e $z = d$. Superpor os modos do guia de onda progressivo ($e^{+ik_z z}$) e regressivo ($e^{-ik_z z}$) para impor $\mathbf{E}_\parallel = \mathbf{0}$ tangencial tanto em $z = 0$ quanto em $z = d$ exige $\sin(k_z d) = 0 \implies k_z = p\pi/d$ para $p$ inteiro. Substituindo na relação de dispersão do guia de onda $\omega^2/v^2 = k_x^2 + k_y^2 + k_z^2$, obtém-se diretamente
$$f_{mnp} = \frac{\omega_{mnp}}{2\pi} = \frac{v}{2}\sqrt{\left(\frac{m}{a}\right)^2 + \left(\frac{n}{b}\right)^2 + \left(\frac{p}{d}\right)^2}.$$
A partir de $Q = \omega_0 U / P_{\text{loss}}$ e da conservação de energia $dU/dt = -P_{\text{loss}}$, obtemos $dU/dt = -(\omega_0/Q)U \implies U(t) = U_0 e^{-\omega_0 t / Q}$, fixando $\tau_E = Q/\omega_0$. Tomando a transformada de Fourier da amplitude do campo amortecido $e^{-i\omega_0 t - t/(2\tau_E)}$, produz-se um espectro de potência lorentziano $|F(\omega)|^2 \propto [(\omega - \omega_0)^2 + (1/(2\tau_E))^2]^{-1}$ com FWHM $\Delta\omega = 1/\tau_E = \omega_0/Q$.

## Exemplo resolvido

Uma cavidade de micro-ondas retangular preenchida com ar tem dimensões $a = 6,0\text{ cm}$, $b = 4,0\text{ cm}$ e $d = 3,0\text{ cm}$ ($c = 3,00 \times 10^8\text{ m/s}$). Encontre a frequência ressonante fundamental $\text{TE}_{101}$ $f_{101}$. Se a cavidade tem $Q = 4000$ enquanto armazena $U = 2,0\text{ mJ}$ de energia, calcule sua largura de banda FWHM $\Delta f$ e a potência de dissipação nas paredes $P_{\text{loss}}$.

1. Frequência fundamental $\text{TE}_{101}$ ($m=1, n=0, p=1$ com $a = 0,060\text{ m}, d = 0,030\text{ m}$):
$$f_{101} = \frac{3,00 \times 10^8}{2}\sqrt{\left(\frac{1}{0,060}\right)^2 + \left(\frac{1}{0,030}\right)^2} = (1,50 \times 10^8)\sqrt{277,78 + 1111,11} = (1,50 \times 10^8)(37,268) \approx 5,59\text{ GHz}.$$
2. Largura de banda: $\Delta f = f_0 / Q = (5,59 \times 10^9\text{ Hz})/4000 \approx 1,40 \times 10^6\text{ Hz} = 1,40\text{ MHz}$.
3. Potência dissipada ($\omega_0 = 2\pi f_0 \approx 3,512 \times 10^{10}\text{ rad/s}$):
$$P_{\text{loss}} = \frac{\omega_0 U}{Q} = \frac{(3,512 \times 10^{10}\text{ s}^{-1})(2,0 \times 10^{-3}\text{ J})}{4000} \approx 17,56\text{ kW}.$$
Verificação de unidades: $\text{s}^{-1}\cdot\text{J} = \text{W}$, e $\text{Hz}/1 = \text{Hz}$.

## Casos limites e validade

- **Limite ideal sem perdas ($Q \to \infty$):** A condutividade das paredes $\sigma \to \infty$, $P_{\text{loss}} \to 0$, $\tau_E \to \infty$ e $\Delta f \to 0$, resultando em linhas ressonantes infinitamente nítidas (função delta).
- **Limite de alta densidade de modos em alta frequência ($f \gg c/a$):** Contar os pontos inteiros da rede $(m, n, p)$ dentro de um octante de raio $2a f/c$ fornece duas polarizações por $(m,n,p)$ e densidade de modos $g(f) = 8\pi f^2 / c^3$ por unidade de volume — o fundamento clássico exato da lei de radiação de corpo negro de Planck!

### Erro comum

Usar $Q = f_0 U / P_{\text{loss}}$ em vez de $Q = 2\pi f_0 U / P_{\text{loss}} = \omega_0 U / P_{\text{loss}}$ (esquecendo o fator de $2\pi$ porque $Q$ é definido por *radiano*, não por *ciclo*). Outra armadilha é tentar excitar um modo de cavidade $\text{TE}_{100}$ (que se anula identicamente quando $p = 0$ porque $\sin(0) = 0$).

## Conceitos relacionados

Esta aula se baseia em Guias de onda retangulares e frequências de corte e em Osciladores forçados e ressonância. Ela fornece a base para Gás de fótons e radiação de corpo negro de Planck.
