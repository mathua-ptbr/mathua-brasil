# Conjunto microcanônico e volume do espaço de fase

Um sistema mecânico isolado com energia fixa $E$, volume $V$ e número de partículas $N$ evolui ao longo de uma hipersuperfície de energia constante no espaço de fase $6N$-dimensional. O **conjunto microcanônico** incorpora o postulado fundamental da mecânica estatística: todo microestado acessível em uma fina casca de energia $[E, E + \Delta E]$ é igualmente provável. Medir o volume do espaço de fase dessa casca em unidades da célula de Planck $h^{3N}$ fornece a entropia $S(E, V, N)$ e deriva temperatura e pressão puramente da geometria.

## Volume do espaço de fase de um gás ideal e de um oscilador harmônico

Um sistema clássico com $f$ graus de liberdade tem contagem de estados semiclássica $\Sigma(E) = \Gamma(E)/h^f$, onde $\Gamma(E) = \int_{H \le E} d^f q\,d^f p$. Para um oscilador harmônico unidimensional $H = p^2/(2m) + \frac{1}{2}m\omega^2 q^2 \le E$, a elipse do espaço de fase tem semieixos $q_{\max} = \sqrt{2E/(m\omega^2)}$ e $p_{\max} = \sqrt{2mE}$, resultando em área $\Gamma(E) = 2\pi E/\omega$ e $\Sigma(E) = E/(\hbar\omega)$. Para $N$ partículas ideais monoatômicas em volume $V$, o raio da esfera de momento é $\sqrt{2mE}$ em $3N$ dimensões, resultando na escala $\Omega \propto V^N E^{3N/2}$.

## Temperatura microcanônica a partir de d(ln Omega)/dE

De $S = k_B \ln \Omega$ e $1/T = (\partial S/\partial E)_{V,N}$, a temperatura microcanônica satisfaz
$$\frac{1}{k_B T} = \left(\frac{\partial \ln \Omega}{\partial E}\right)_{V,N}.$$
Se $\Omega(E) \propto E^{\alpha}$ com $\alpha \gg 1$, então $1/(k_B T) = \alpha / E$, resultando imediatamente em $E = \alpha k_B T$ (assim, $\alpha = 3N/2$ fornece $E = \frac{3}{2}Nk_B T$).

## Equilíbrio térmico a partir da maximização da multiplicidade conjunta

Quando dois subsistemas isolados trocam energia com $E_{\text{tot}} = E_1 + E_2$ fixo, a multiplicidade combinada $\Omega_{\text{tot}}(E_1) = \Omega_1(E_1)\Omega_2(E_{\text{tot}} - E_1)$ é maximizada quando $\partial \ln \Omega_{\text{tot}} / \partial E_1 = 0$:
$$\frac{\partial \ln \Omega_1}{\partial E_1} = \frac{\partial \ln \Omega_2}{\partial E_2} \implies T_1 = T_2.$$
De modo análogo, $P/T = k_B (\partial \ln \Omega / \partial V)_{E,N}$ recupera $PV = Nk_B T$ a partir de $\Omega \propto V^N$.

## Definição

O **conjunto microcanônico** descreve um sistema isolado $(E, V, N)$ com densidade de probabilidade uniforme $\rho(\mathbf{q}, \mathbf{p}) = 1/\Omega$ sobre a casca acessível $[E, E + \Delta E]$. O volume do espaço de fase $\Gamma$ tem unidades do SI $(\text{J}\cdot\text{s})^f$ compatíveis com $h^f$ ($h = 6,626 \times 10^{-34}\text{ J}\cdot\text{s}$), tornando $\Omega$ adimensional.

## Dedução

Para $N$ partículas livres em volume $V$, o volume acessível de coordenadas é $V^N$ e a condição de momento $\sum_{j=1}^{3N} p_j^2 \le 2mE$ define uma bola $3N$-dimensional de raio $R = \sqrt{2mE}$ cujo volume é $V_{3N}(R) = \frac{\pi^{3N/2}}{\Gamma(3N/2 + 1)} R^{3N}$. Assim, $\Sigma(E, V, N) \propto V^N E^{3N/2}$. Derivando $\ln \Sigma = N \ln V + \frac{3N}{2}\ln E + \text{const}$ obtém-se
$$\frac{1}{k_B T} = \left(\frac{\partial \ln \Sigma}{\partial E}\right)_{V,N} = \frac{3N}{2E} \implies E = \frac{3}{2}Nk_B T,$$
$$\frac{P}{k_B T} = \left(\frac{\partial \ln \Sigma}{\partial V}\right)_{E,N} = \frac{N}{V} \implies PV = Nk_B T.$$
Como $N \sim 10^{23}$, usar a casca fina $\Omega = (\partial \Sigma/\partial E)\Delta E$ em vez da bola completa $\Sigma$ altera $\ln \Omega$ em apenas $O(\ln N)$, completamente desprezível em comparação com $O(N)$.

## Exemplo resolvido

Um sistema clássico com $f = 60$ graus de liberdade quadráticos tem multiplicidade do espaço de fase com escala $\Omega(E, V) = C V^{20} E^{30}$. Encontre sua energia microcanônica $E$ em $T = 400\text{ K}$ em unidades de $k_B T$ e determine $PV/(k_B T)$.

Derivando $\ln \Omega = \ln C + 20\ln V + 30\ln E$:
$$\frac{1}{k_B T} = \frac{\partial \ln \Omega}{\partial E} = \frac{30}{E} \implies E = 30\,k_B T,$$
$$\frac{P}{k_B T} = \frac{\partial \ln \Omega}{\partial V} = \frac{20}{V} \implies \frac{PV}{k_B T} = 20.$$
Verificação dimensional: $E/(k_B T) = 30$ e $PV/(k_B T) = 20$ são números puros adimensionais compatíveis com $N = 20$ moléculas com 3 modos translacionais cada.

## Casos limites e validade

Em dimensões altas ($N \to \infty$), quase todo o volume de uma bola $3N$-dimensional concentra-se dentro de uma casca exponencialmente fina em sua fronteira, explicando por que $\ln \Sigma(E)$ e $\ln \Omega(E, \Delta E)$ produzem termodinâmicas idênticas. Para sistemas de spin com um limite superior de energia, $\Omega(E)$ diminui acima da energia do ponto médio, tornando $\partial \ln \Omega / \partial E < 0$ — fisicamente realizado como **temperaturas absolutas negativas de spin**, que são *mais quentes* que $+\infty\text{ K}$ porque transferem energia para qualquer sistema de temperatura positiva.

### Erro comum

Pensar que uma temperatura microcanônica negativa de spin é mais fria que $0\text{ K}$ inverte a ordenação térmica. Como o calor flui de menor $1/T$ para maior $1/T$, uma temperatura negativa $T$ ($1/T < 0$) é estritamente mais quente que uma temperatura positiva $T$ ($1/T > 0$).

## Conceitos relacionados

Esta aula se baseia em Microestados, multiplicidade e entropia de Boltzmann e em Dinâmica hamiltoniana e espaço de fase. Ela leva diretamente ao Conjunto canônico e pesos de Boltzmann e à Densidade quântica de estados no espaço de momento.
