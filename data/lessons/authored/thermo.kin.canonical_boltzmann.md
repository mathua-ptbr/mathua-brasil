# Conjunto canônico e pesos de Boltzmann

A maioria dos sistemas físicos não é isolada a energia fixa; eles trocam calor livremente com um grande reservatório mantido a temperatura fixa $T$. Nesse **conjunto canônico**, a probabilidade de encontrar o sistema pequeno em qualquer microestado $i$ de energia $E_i$ decai exponencialmente com a energia por meio do **fator de Boltzmann** $e^{-E_i / (k_B T)}$. Esse único peso exponencial governa a espectroscopia atômica, o paramagnetismo, as taxas de ativação química e todo modelo estatístico a temperatura finita.

## Fator de Boltzmann e probabilidades relativas de estados

Para um sistema em equilíbrio térmico com um reservatório à temperatura $T$ ($\beta = 1/(k_B T)$), a probabilidade do microestado $i$ com energia $E_i$ é
$$P_i = \frac{e^{-\beta E_i}}{Z}, \qquad Z = \sum_j e^{-\beta E_j}, \qquad \frac{P_2}{P_1} = \exp\!\left(-\frac{E_2 - E_1}{k_B T}\right).$$

## Populações térmicas de um sistema de dois níveis e energia de Schottky

Considere um sistema de dois estados com energias 0 e $\Delta > 0$. Sua função de partição é $Z = 1 + e^{-\beta \Delta}$, o que fornece a probabilidade de excitação e a energia média
$$P_{\text{exc}} = \frac{e^{-\beta \Delta}}{1 + e^{-\beta \Delta}} = \frac{1}{e^{\beta \Delta} + 1}, \qquad \langle E \rangle = \frac{\Delta}{e^{\beta \Delta} + 1}.$$
Para níveis simétricos $-\varepsilon$ e $+\varepsilon$ (um dipolo de spin $1/2$ em um campo magnético), $\langle E \rangle = -\varepsilon \tanh(\beta \varepsilon)$.

## Razões de ocupação de níveis de energia degenerados

Quando o nível de energia $E_i$ compreende $g_i$ microestados distintos de energia idêntica, somar os pesos de Boltzmann iguais fornece a razão de população do nível
$$\frac{P(E_2)}{P(E_1)} = \frac{g_2}{g_1}\exp\!\left(-\frac{E_2 - E_1}{k_B T}\right).$$
Se $g_2 > g_1$ e $k_B T$ for grande o suficiente para que $g_2 e^{-\beta \Delta E} > g_1$, o *nível* de energia mais alta pode conter mais população total do que o nível fundamental, ainda que cada microestado excitado individual permaneça menos provável.

## Definição

O **conjunto canônico** fixa $(T, V, N)$ com temperatura inversa $\beta = 1/(k_B T)$ (unidade SI $\text{J}^{-1}$). O **fator de Boltzmann** $e^{-\beta E_i}$, a **degenerescência** $g_i$ e a **probabilidade** $P_i$ são adimensionais, com $\sum_i P_i = 1$. Em física atômica, $k_B \approx 8{,}617 \times 10^{-5}\text{ eV/K}$ permite expressar energias em $\text{eV}$.

## Dedução

Coloque um sistema pequeno $S$ em contato térmico com um reservatório enorme $R$, de modo que $E_{\text{tot}} = E_S + E_R$ seja fixo. Pelo postulado microcanônico, a probabilidade $P_i$ de $S$ ocupar um único microestado de energia $E_i$ é proporcional à multiplicidade restante do reservatório $\Omega_R(E_{\text{tot}} - E_i) = \exp[S_R(E_{\text{tot}} - E_i)/k_B]$. Como $E_i \ll E_{\text{tot}}$, expanda $S_R$ em série de Taylor até a primeira ordem:
$$S_R(E_{\text{tot}} - E_i) \approx S_R(E_{\text{tot}}) - \left(\frac{\partial S_R}{\partial E_R}\right)_{V,N} E_i = S_R(E_{\text{tot}}) - \frac{E_i}{T}.$$
Exponenciando, obtém-se $P_i \propto \Omega_R(E_{\text{tot}}) e^{-E_i/(k_B T)}$. Normalizando $\sum_i P_i = 1$, obtém-se $P_i = e^{-\beta E_i}/Z$.

## Exemplo resolvido

Um átomo tem um estado fundamental não degenerado ($g_1 = 1$, $E_1 = 0$) e um estado excitado triplamente degenerado ($g_2 = 3$, $E_2 = \Delta$). À temperatura $T$ em que $\beta \Delta = \ln 6$, encontre a razão de populações $P(E_2)/P(E_1)$ e a probabilidade do nível excitado $P(E_2)$.

Calcule $e^{-\beta \Delta} = e^{-\ln 6} = 1/6$. Incluindo as degenerescências:
$$\frac{P(E_2)}{P(E_1)} = \frac{g_2}{g_1}e^{-\beta \Delta} = \frac{3}{1}\cdot\frac{1}{6} = \frac{1}{2} = 0{,}50.$$
A função de partição é $Z = 1 + 3(1/6) = 3/2 = 1{,}50$, logo
$$P(E_2) = \frac{3(1/6)}{1{,}50} = \frac{0{,}50}{1{,}50} = \frac{1}{3} \approx 0{,}333.$$
Verificação dimensional: $\beta \Delta$ é adimensional, e $P(E_1) + P(E_2) = 2/3 + 1/3 = 1$.

## Casos limites e validade

Quando $T \to 0$ ($\beta \to \infty$), $e^{-\beta \Delta} \to 0$ e o sistema congela em seu estado fundamental ($P_1 \to 1$, $\langle E \rangle \to 0$). Quando $T \to \infty$ ($\beta \to 0$), todos os fatores de Boltzmann tendem a 1 e cada microestado se torna igualmente provável ($P_{\text{exc}} \to g_2/(g_1 + g_2)$). A dedução pressupõe que o banho é muito maior que o sistema ($E_i \ll E_{\text{tot}}$) e que as interações através da fronteira são fracas.

### Erro comum

Esquecer de multiplicar pela degenerescência do nível $g_i$ ao comparar *níveis de energia* (como o hidrogênio $n = 2$ com $g_2 = 8$ versus $n = 1$ com $g_1 = 2$) subestima a população do nível excitado por um fator $g_2/g_1$. Sempre verifique se o problema especifica um único microestado ou um nível de energia degenerado.

## Conceitos relacionados

Esta aula se apoia em Conjunto microcanônico e volume do espaço de fases e Energia livre de Helmholtz e equilíbrio a $T$ constante. Ela prepara diretamente para Função de partição canônica e energia livre e Modelo de Ising e transições de fase de campo médio.
