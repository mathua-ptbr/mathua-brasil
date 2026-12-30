# Espalhamento Compton e momento do fóton

Enquanto o efeito fotoelétrico mostrou que a luz transfere energia em quanta discretos, o experimento de espalhamento de raios X de Arthur Compton, em 1923, provou que cada fóton também carrega momento relativístico bem definido $p = E/c = h/\lambda$. O espalhamento clássico de Thomson prevê ondas reirradiadas exatamente no comprimento de onda incidente, em todos os ângulos. Compton, em vez disso, mediu um segundo pico de raios X deslocado para comprimentos de onda maiores, unicamente em função do ângulo de espalhamento $\theta$, compatível com uma colisão elástica relativística entre um fóton e um elétron praticamente livre.

## Momento do fóton e comprimento de onda de Compton

Um fóton sem massa obedece a $E = pc$, o que fixa o módulo do seu momento em $p = hf/c = h/\lambda$. A escala de comprimento característica é o comprimento de onda de Compton do elétron $\lambda_C = h/(m_e c) \approx 2{,}426\,\mathrm{pm}$, o comprimento de onda de um fóton cuja energia é igual a $m_e c^2 = 511\,\mathrm{keV}$.

## Fórmula do deslocamento de Compton

Espalhar um fóton de comprimento de onda $\lambda$ por um ângulo $\theta$ em um elétron livre estacionário resulta em $\Delta\lambda = \lambda' - \lambda = \lambda_C(1 - \cos\theta)$. O deslocamento é independente do $\lambda$ incidente e atinge o máximo de $2\lambda_C \approx 4{,}853\,\mathrm{pm}$ no retroespalhamento ($\theta = 180^\circ$).

## Energia do fóton espalhado e recuo do elétron

Converter $\lambda'$ em energia dá $E' = E / [1 + (E/(m_e c^2))(1 - \cos\theta)]$. A conservação de energia fixa a energia cinética do elétron em recuo em $K_e = E - E'$, atingindo o máximo na borda de Compton ($\theta = 180^\circ$).

## Definição

Para um fóton incidente de comprimento de onda $\lambda > 0$ ($\mathrm{m}$, dimensão $L$), energia $E = hc/\lambda$ ($\mathrm{keV}$) e momento $p = h/\lambda$ ($\mathrm{kg\cdot m/s}$) espalhando-se por um ângulo $\theta \in [0, \pi]$ em um elétron livre ($m_e c^2 = 511\,\mathrm{keV}$, $\lambda_C = h/(m_e c) = 2{,}4263\,\mathrm{pm}$):
$$\Delta\lambda = \lambda' - \lambda = \lambda_C(1 - \cos\theta), \qquad E' = \frac{E}{1 + \frac{E}{m_e c^2}(1 - \cos\theta)}, \qquad K_e = E - E'.$$

## Dedução

Escreva os quadrimomentos $P_\gamma = (E/c, \mathbf{p})$, $P_\gamma' = (E'/c, \mathbf{p}')$ com $\mathbf{p}\cdot\mathbf{p}' = pp'\cos\theta$ e $P_e = (m_e c, \mathbf{0})$. Elevando ao quadrado a conservação de quadrimomento $P_e' = P_\gamma + P_e - P_\gamma'$ via $P_e'^2 = P_e^2 = m_e^2 c^2$ e $P_\gamma^2 = P_\gamma'^2 = 0$, obtém-se
$$0 = 2 P_\gamma\cdot P_e - 2 P_\gamma'\cdot P_e - 2 P_\gamma\cdot P_\gamma' \implies m_e(E - E') = \frac{E E'}{c^2}(1 - \cos\theta).$$
Dividindo por $m_e E E'/(hc)$ e substituindo $\lambda = hc/E$, obtém-se $\lambda' - \lambda = \frac{h}{m_e c}(1 - \cos\theta)$.

## Exemplo resolvido

Um fóton de raios X ($\lambda = 20{,}0\,\mathrm{pm}$) espalha-se a $\theta = 60^\circ$ em um elétron livre estacionário. Usando $\lambda_C = 2{,}43\,\mathrm{pm}$ e $hc = 1240\,\mathrm{keV\cdot pm}$, determine $\Delta\lambda$, $\lambda'$ e $K_e$.

1. Deslocamento ($\cos 60^\circ = 0{,}5$): $\Delta\lambda = 2{,}43(1 - 0{,}5) = 1{,}215\,\mathrm{pm}$. Verificação de unidades: $(1 - \cos\theta)$ adimensional vezes $\mathrm{pm}$ dá $\mathrm{pm}$.
2. Comprimento de onda espalhado: $\lambda' = 20{,}0 + 1{,}215 = 21{,}215\,\mathrm{pm}$.
3. Recuo do elétron: $E = 1240/20{,}0 = 62{,}00\,\mathrm{keV}$ e $E' = 1240/21{,}215 \approx 58{,}45\,\mathrm{keV}$, logo $K_e = 62{,}00 - 58{,}45 = 3{,}55\,\mathrm{keV}$.

## Casos limites e validade

Para luz visível ($E \ll m_e c^2$, $\lambda \gg \lambda_C$), $\Delta\lambda/\lambda \ll 1$ recupera o espalhamento elástico clássico de Thomson ($\lambda' \approx \lambda$). Em $\theta \to 0$, $\Delta\lambda \to 0$. Se a energia do fóton for comparável à energia de ligação atômica, elétrons internos fortemente ligados recuam com a massa atômica total $M \gg m_e$, produzindo um pico não deslocado ($\Delta\lambda \propto h/(Mc) \approx 0$).

### Erro comum

Os estudantes às vezes usam a energia cinética não relativística $p_e^2/(2m_e)$ na dedução ou fazem $1 - \cos 180^\circ = 1$ em vez de 2. O deslocamento máximo ocorre em $\theta = 180^\circ$ com $\Delta\lambda_{\max} = 2\lambda_C$.

## Conceitos relacionados

Esta aula se baseia em Quanta de luz e o efeito fotoelétrico e em Energia relativística e quadrimomento. Ela leva diretamente às ondas de matéria de de Broglie e à difração de elétrons.
