# Condensação de Bose-Einstein

Quando um gás 3D de bósons conservados sem interação é resfriado abaixo de uma temperatura crítica bem definida $T_c$, o contínuo de estados de momento excitados não consegue mais acomodar todas as $N$ partículas, mesmo na fugacidade máxima permitida $z = 1$. Os átomos excedentes não têm para onde ir, a não ser o único orbital fundamental de momento zero, produzindo uma onda de matéria quântica macroscópica — um **condensado de Bose-Einstein (CBE)** — observável em vapores alcalinos ultrafrios e intimamente ligado ao hélio líquido superfluido.

## Temperatura crítica da transição de CBE T_c e escala com a densidade

Igualando a densidade saturada dos estados excitados à densidade numérica total $n = N/V$ em $z = 1$, obtém-se $n \lambda_T(T_c)^3 = \zeta(3/2) \approx 2{,}612$, o que resulta em
$$T_c = \frac{2\pi \hbar^2}{m k_B}\left(\frac{n}{\zeta(3/2)}\right)^{2/3} \propto \frac{n^{2/3}}{m}.$$
Aumentar a densidade por um fator de 8 multiplica $T_c$ por $8^{2/3} = 4$; átomos mais leves condensam em temperaturas mais altas.

## Fração condensada N_0 / N abaixo de T_c

Para $T < T_c$, $\mu$ permanece fixado em $0^-$ ($z \approx 1$), de modo que a população dos estados excitados escala puramente como $N_{\text{exc}} = V \zeta(3/2)/\lambda_T^3 = N(T/T_c)^{3/2}$. A conservação $N = N_0 + N_{\text{exc}}$ fornece a **fração condensada**:
$$\frac{N_0}{N} = 1 - \left(\frac{T}{T_c}\right)^{3/2} \quad (0 \le T \le T_c), \qquad \frac{N_0}{N} = 0 \quad (T \ge T_c).$$

## Depleção térmica dos estados excitados e pressão abaixo de T_c

As partículas no condensado $k = 0$ carregam energia cinética zero, entropia zero e pressão zero. Apenas os $N_{\text{exc}}$ átomos térmicos contribuem para $U$ e $P = \frac{2}{3}U/V$, resultando em
$$U(T) \propto V T^{5/2}, \qquad P(T) \propto T^{5/2}\text{ (independente de }V\text{)}, \qquad C_V(T) \propto T^{3/2}\quad (T < T_c).$$

## Definição

A **temperatura crítica de CBE** $T_c$ tem unidade SI $\text{K}$; a **fração condensada** $N_0/N \in [0, 1]$ e $\zeta(3/2) \approx 2{,}6124$ são adimensionais; $n = N/V$ tem unidade $\text{m}^{-3}$.

## Dedução

Separando a contagem total de partículas no orbital $k = 0$ e na integral do contínuo sobre $k > 0$, obtém-se
$$N = N_0 + \frac{V}{\lambda_T^3}g_{3/2}(z).$$
Como $g_{3/2}(z)$ cresce monotonicamente em $(0, 1]$ até seu máximo $\zeta(3/2)$, os estados excitados podem acomodar no máximo $N_{\text{exc},\max}(T) = V \zeta(3/2)/\lambda_T^3 \propto V T^{3/2}$. Definindo $T_c$ por $N_{\text{exc},\max}(T_c) = N$, obtém-se $N_{\text{exc},\max}(T) = N(T/T_c)^{3/2}$ para todo $T \le T_c$. Subtraindo de $N$, obtém-se $N_0/N = 1 - (T/T_c)^{3/2}$. Calculando $U = \int_0^\infty \varepsilon g(\varepsilon) n_{\text{BE}}(\varepsilon)\,d\varepsilon$ em $z = 1$, obtém-se $U = \frac{3}{2} \frac{\zeta(5/2)}{\zeta(3/2)} N k_B T (T/T_c)^{3/2} \propto V T^{5/2}$, de modo que $P = \frac{2}{3}U/V = \frac{\zeta(5/2)}{\lambda_T^3} k_B T \propto T^{5/2}$ é independente de $V$.

## Exemplo resolvido

Um gás de Bose ultrafrio em uma caixa uniforme tem temperatura crítica $T_c = 400\text{ nK}$ e número total de átomos $N = 8{,}0 \times 10^5$. Encontre a fração condensada e o número de átomos condensados $N_0$ em $T = 100\text{ nK}$, e encontre o novo $T_c$ se a densidade $n$ aumentar por um fator de 27.

Em $T/T_c = 100/400 = 1/4$, $(T/T_c)^{3/2} = (1/4)^{3/2} = 1/8 = 0{,}125$:
$$\frac{N_0}{N} = 1 - 0{,}125 = 0{,}875, \qquad N_0 = 0{,}875 \times 8{,}0 \times 10^5 = 7{,}0 \times 10^5\text{ átomos}.$$
Aumentar a densidade por um fator de 27 multiplica $T_c$ por $27^{2/3} = 9$:
$$T_c' = 9 \times 400\text{ nK} = 3600\text{ nK}.$$
Verificação dimensional: $(T/T_c)^{3/2}$ e $27^{2/3}$ são adimensionais, preservando $\text{nK}$ e as contagens de átomos.

## Casos limites e validade

Quando $T \to 0$, $N_0/N \to 1$ e $C_V \propto T^{3/2} \to 0$, em concordância com a terceira lei. Em $T = T_c$, $C_V(T)$ exibe uma famosa cúspide (contínua, com derivada descontínua) atingindo $C_V(T_c) \approx 1{,}925 N k_B$, acima do valor clássico $\frac{3}{2}Nk_B$. Em gases com armadilha harmônica ($g(\varepsilon) \propto \varepsilon^2$), o expoente muda para $N_0/N = 1 - (T/T_c)^3$.

### Erro comum

Aplicar $N_0/N = 1 - (T/T_c)^{3/2}$ a uma *armadilha harmônica* 3D em vez de uma caixa uniforme usa o expoente errado ($3/2$ em vez de 3), ou aplicá-la em $T > T_c$ produz uma fração condensada negativa. Sempre verifique tanto o potencial de confinamento quanto $T \le T_c$.

## Conceitos relacionados

Esta aula se baseia na estatística de Bose-Einstein e nos limites do potencial químico.
