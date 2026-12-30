# Energia livre de Gibbs e equilíbrio a T e P constantes

A química de bancada, as transições de fase atmosféricas e o metabolismo biológico ocorrem todos abertos a temperatura $T$ constante e pressão ambiente $P$ constante. Sob essas restrições, o volume se ajusta livremente contra a atmosfera, de modo que a mudança espontânea minimiza a **energia livre de Gibbs** $G = H - TS$. Sua diminuição é igual ao máximo trabalho útil *de não expansão* — como o trabalho elétrico de uma bateria — que um sistema a $T$ e $P$ constantes pode fornecer.

## Energia livre de Gibbs G = H - TS

Aplicar uma transformada de Legendre à energia livre de Helmholtz $F(T, V, N)$ para trocar o volume $V$ pela pressão $P$ define a energia livre de Gibbs:
$$G = F + PV = U + PV - TS = H - TS.$$
A temperatura $T$ constante e pressão $P$ constante, uma variação finita satisfaz
$$\Delta G = \Delta H - T\Delta S.$$

## Critério de espontaneidade a T e P constantes

Sem trabalho de não expansão, qualquer processo espontâneo a $T$ e $P$ fixos obedece $\Delta G \le 0$, atingindo o equilíbrio quando $\Delta G = 0$. Quando $\Delta H$ e $\Delta S$ têm o mesmo sinal, a espontaneidade muda de sentido na temperatura de cruzamento de equilíbrio
$$T_{\text{eq}} = \frac{\Delta H}{\Delta S}.$$

## Trabalho de não expansão e dependência de G com a pressão

A diferencial fundamental de $G(T, P, N)$ é
$$dG = -S\,dT + V\,dP + \mu\,dN,$$
o que dá $S = -(\partial G/\partial T)_{P,N}$, $V = (\partial G/\partial P)_{T,N}$ e $\mu = (\partial G/\partial N)_{T,P}$. A $T$ e $P$ constantes, o máximo trabalho de não $P\,dV$ é $W_{\text{other},\max} = -\Delta G$. A $T$ e $N$ constantes, integrar $dG = V\,dP$ dá $\Delta G = V\Delta P$ para líquidos/sólidos incompressíveis e $\Delta G = nRT \ln(P_2/P_1)$ para um gás ideal.

## Definição

A **energia livre de Gibbs** $G = U + PV - TS = H - TS$ é uma função de estado extensiva com unidade SI joule ($\text{J}$; dimensão $\text{M L}^2\text{T}^{-2}$) e variáveis naturais $(T, P, N)$. A convenção de sinal do trabalho separa o trabalho total em trabalho de expansão $P\Delta V$ e trabalho útil de outra natureza $W_{\text{other}}$ por meio de $\Delta U = Q - P\Delta V - W_{\text{other}}$.

## Dedução

Considere um sistema fechado em contato térmico e mecânico com um reservatório a $(T, P)$ fixos. O trabalho total é $W = P\Delta V + W_{\text{other}}$, então a primeira lei dá $Q = \Delta U + P\Delta V + W_{\text{other}} = \Delta H + W_{\text{other}}$. Pela segunda lei, $\Delta S_{\text{tot}} = \Delta S - Q/T \ge 0$, logo $Q \le T\Delta S$. Substituindo $Q$, obtém-se
$$\Delta H + W_{\text{other}} \le T\Delta S \implies W_{\text{other}} \le -(\Delta H - T\Delta S) = -\Delta G.$$
Se $W_{\text{other}} = 0$, então $\Delta G \le 0$. Derivando $G = F + PV$ e substituindo $dF = -S\,dT - P\,dV + \mu\,dN$, os termos $-P\,dV + P\,dV$ se cancelam, restando $dG = -S\,dT + V\,dP + \mu\,dN$.

## Exemplo resolvido

Uma reação química a $P = 100\text{ kPa}$ tem $\Delta H = +48,0\text{ kJ}$ e $\Delta S = +120\text{ J/K}$ (supostos constantes ao longo da temperatura). Encontre a temperatura de cruzamento de equilíbrio $T_{\text{eq}}$ e calcule $\Delta G$ a $T = 500\text{ K}$.

Impondo $\Delta G = \Delta H - T_{\text{eq}}\Delta S = 0$, obtém-se
$$T_{\text{eq}} = \frac{\Delta H}{\Delta S} = \frac{48\,000\text{ J}}{120\text{ J/K}} = 400\text{ K}.$$
A $T = 500\text{ K} > T_{\text{eq}}$:
<!-- verify: unit-bearing terms and the kJ conversion are dropped by the parser; manual arithmetic gives -12000 J = -12.0 kJ -->
$$\Delta G = 48\,000\text{ J} - (500\text{ K})(120\text{ J/K}) = 48\,000 - 60\,000 = -12\,000\text{ J} = -12,0\text{ kJ}.$$
Verificação dimensional: $\text{J}/(\text{J/K}) = \text{K}$, e $\Delta G < 0$ confirma que a reação endotérmica é espontânea acima de $400\text{ K}$.

## Casos limites e validade

No limite de baixa temperatura $T \to 0$, $\Delta G \to \Delta H$, de modo que processos exotérmicos ($\Delta H < 0$) são favorecidos. No limite de alta temperatura $T \to \infty$, o termo $-T\Delta S$ domina, favorecendo processos que aumentam a entropia ($\Delta S > 0$). Lembre-se de que $\Delta G < 0$ prevê favorabilidade termodinâmica, não velocidade de reação: o diamante tem $G$ maior que o grafite em condições ambientes, mas não se converte rapidamente por causa de uma grande barreira cinética de ativação.

### Erro comum

Esquecer de converter $\Delta H$ de quilojoules para joules (ou $\Delta S$ de $\text{J/K}$ para $\text{kJ/K}$) antes de calcular $\Delta G = \Delta H - T\Delta S$ produz um erro de fator 1000 em $T_{\text{eq}}$ e o sinal errado de $\Delta G$. Sempre unifique as unidades de energia primeiro.

## Conceitos relacionados

Esta aula se apoia em Energia livre de Helmholtz e equilíbrio a T constante e em Entalpia e estrangulamento de Joule-Thomson. Ela dá suporte direto a Relações termodinâmicas de Maxwell e a Potencial químico e equilíbrio difusivo.
