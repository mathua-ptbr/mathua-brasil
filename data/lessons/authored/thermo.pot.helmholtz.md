# Energia livre de Helmholtz e equilíbrio a T constante

Sistemas de laboratório raramente se encontram em isolamento térmico perfeito; em vez disso, trocam calor com um banho ao redor a temperatura fixa $T$. Controlar $T$ em vez da entropia $S$ transforma o princípio de mínimo da energia interna na minimização da **energia livre de Helmholtz** $F = U - TS$. Fisicamente, $F$ equilibra a tendência a baixa energia com a tendência a alta entropia, e sua diminuição limita o trabalho mecânico máximo extraível a temperatura constante.

## Energia livre de Helmholtz F = U - TS

Substituir a variável natural $S$ de $U(S, V, N)$ por sua conjugada $T = (\partial U/\partial S)_V$ por meio de uma transformada de Legendre define a energia livre de Helmholtz:
$$F = U - TS, \qquad \Delta F_T = \Delta U - T\Delta S.$$
Para qualquer processo espontâneo a $T$, $V$ e $N$ fixos, $\Delta F \le 0$, atingindo um mínimo no equilíbrio.

## Trabalho isotérmico máximo a partir de Delta F

Para um sistema em contato com um único reservatório térmico à temperatura $T$, o trabalho mecânico total realizado pelo sistema não pode exceder a diminuição de sua energia livre de Helmholtz:
$$W \le -\Delta F, \qquad W_{\max} = -\Delta F = T\Delta S - \Delta U.$$
Para um gás ideal expandindo-se isotermicamente de $V_1$ a $V_2$, $\Delta U = 0$ e $\Delta S = nR\ln(V_2/V_1)$, logo $\Delta F = -nRT\ln(V_2/V_1)$ e $W_{\max} = nRT\ln(V_2/V_1)$.

## Pressão e entropia a partir das derivadas parciais de F

Tomando a diferencial de $F = U - TS$ e substituindo $dU = T\,dS - P\,dV + \mu\,dN$, obtém-se
$$dF = -S\,dT - P\,dV + \mu\,dN.$$
Assim, a equação de estado, a entropia e o potencial químico seguem imediatamente como primeiras derivadas parciais:
$$S = -\left(\frac{\partial F}{\partial T}\right)_{V,N}, \qquad P = -\left(\frac{\partial F}{\partial V}\right)_{T,N}, \qquad \mu = \left(\frac{\partial F}{\partial N}\right)_{T,V}.$$

## Definição

A **energia livre de Helmholtz** $F = U - TS$ é um potencial termodinâmico extensivo com unidade SI joule ($\text{J}$; dimensão $\text{M L}^2\text{T}^{-2}$) e variáveis naturais $(T, V, N)$. Sua diferencial $dF = -S\,dT - P\,dV + \mu\,dN$ usa a convenção padrão de sinal para o trabalho $W = \int P\,dV$ e $\Delta U = Q - W$.

## Dedução

Considere um sistema fechado em contato diatérmico com um reservatório térmico à temperatura fixa $T$. A variação de entropia total do sistema mais o reservatório satisfaz $\Delta S_{\text{tot}} = \Delta S - Q/T \ge 0$, em que $Q$ é o calor que entra no sistema. Assim, $Q \le T\Delta S$. Substituindo $Q = \Delta U + W$ da primeira lei, obtém-se
$$\Delta U + W \le T\Delta S \implies W \le -(\Delta U - T\Delta S) = -\Delta F.$$
A volume constante e sem trabalho de não expansão ($W = 0$), isso se reduz a $\Delta F \le 0$. Enquanto isso, diferenciando $F = U - TS$, obtém-se $dF = dU - T\,dS - S\,dT = (T\,dS - P\,dV + \mu\,dN) - T\,dS - S\,dT = -S\,dT - P\,dV + \mu\,dN$.

## Exemplo resolvido

A $T = 300\text{ K}$ fixos, um processo químico em um recipiente rígido tem $\Delta U = -12,0\text{ kJ}$ e $\Delta S = -30,0\text{ J/K}$. Calcule $\Delta F$ e determine se o processo é espontâneo, e também avalie $W_{\max}$ se $n = 2,0\text{ mol}$ de gás ideal se expande isotermicamente de $V_1 = 0,010\text{ m}^3$ a $V_2 = 0,030\text{ m}^3$ a $300\text{ K}$.

Para o processo no recipiente rígido:
$$\Delta F = \Delta U - T\Delta S = -12\,000\text{ J} - (300\text{ K})(-30,0\text{ J/K}) = -12\,000 + 9000 = -3000\text{ J} = -3,0\text{ kJ}.$$
Como $\Delta F < 0$, o processo é espontâneo a $300\text{ K}$. Para a expansão isotérmica ($\ln 3 \approx 1,0986$):
$$W_{\max} = -\Delta F = nRT\ln(V_2/V_1) = 2,0 \times 8,314 \times 300 \times 1,0986 = 5480\text{ J}.$$
Verificação dimensional: $\text{K}\cdot(\text{J/K}) = \text{J}$.

## Casos limites e validade

No limite de temperatura zero $T \to 0\text{ K}$, o termo entrópico $TS$ se anula e $F \to U$, de modo que o equilíbrio minimiza apenas a energia interna. No limite de alta temperatura $T \to \infty$, o termo $-TS$ domina sobre $U$ e o equilíbrio favorece estados desordenados de alta entropia. Observe que $\Delta F \le 0$ rege a espontaneidade especificamente a $(T, V)$ constantes; se a pressão, e não o volume, for mantida constante, deve-se minimizar a energia livre de Gibbs $G$.

### Erro comum

Supor que um $\Delta S$ negativo torna um processo impossível a $T$ constante ignora o calor liberado para o reservatório: desde que $\Delta U < T\Delta S$ (suficientemente exotérmico para que $\Delta F < 0$), o ganho de entropia do reservatório supera a queda de entropia do sistema e a entropia total ainda aumenta.

## Conceitos relacionados

Esta aula se baseia na Identidade termodinâmica fundamental e na Transformada de Legendre. Ela fundamenta a Energia livre de Gibbs e o equilíbrio a T-P constantes e o Ensemble canônico e pesos de Boltzmann.
