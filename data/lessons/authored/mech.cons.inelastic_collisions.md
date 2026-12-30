# Colisões inelásticas e coeficiente de restituição

A maioria das colisões macroscópicas — acoplar vagões de trem, segurar uma bola de futebol, quicar uma bola de basquete ou disparar um dardo contra um pêndulo balístico — dissipa parte da energia cinética inicial em deformação permanente, som e calor. O momento linear permanece estritamente conservado durante o breve impacto isolado, enquanto a energia cinética cai por uma quantidade controlada pelo coeficiente de restituição adimensional $e$, que faz a transição suave entre a aderência perfeitamente inelástica ($e = 0$) e o rebote perfeitamente elástico ($e = 1$).

## Definição

Para uma colisão frontal unidimensional de massas $m_1, m_2 > 0$ ($\text{kg}$) com velocidades iniciais $v_{1i}, v_{2i}$ e velocidades finais $v_{1f}, v_{2f}$ ($\text{m/s}$, $v_{1i} \neq v_{2i}$), o coeficiente de restituição de Newton $e$ (adimensional, $0 \le e \le 1$) é
$$e = -\frac{v_{2f} - v_{1f}}{v_{2i} - v_{1i}} = \frac{v_{2f} - v_{1f}}{v_{1i} - v_{2i}}.$$
A conservação do momento $m_1 v_{1i} + m_2 v_{2i} = m_1 v_{1f} + m_2 v_{2f}$ sempre vale em um impacto isolado. A energia cinética perdida é $\Delta K_{\text{loss}} = K_i - K_f \ge 0$ ($\text{J}$).

## Colisões perfeitamente inelásticas e dissipação de energia

Quando $e = 0$, os dois corpos ficam unidos e se movem com uma única velocidade final comum
$$v_f = \frac{m_1 v_{1i} + m_2 v_{2i}}{m_1 + m_2}.$$
Isso maximiza a perda de energia cinética entre todos os resultados que conservam o momento; quando $m_2$ parte do repouso, a fração da energia cinética perdida é igual a $m_2/(m_1 + m_2)$.

## Coeficiente de restituição e rebote parcial

Para $0 \le e \le 1$ arbitrário, resolver a conservação do momento junto com $v_{2f} - v_{1f} = e(v_{1i} - v_{2i})$ fornece
$$v_{1f} = \frac{(m_1 - e m_2)v_{1i} + m_2(1 + e)v_{2i}}{m_1 + m_2}, \qquad v_{2f} = \frac{m_1(1 + e)v_{1i} + (m_2 - e m_1)v_{2i}}{m_1 + m_2}.$$
Para uma bola solta de uma altura $h_0$ sobre um piso de massa muito grande, $v_i = \sqrt{2gh_0}$ e a velocidade de rebote é $v_f = e v_i$, de modo que a altura de rebote é $h_1 = e^2 h_0$ e $e = \sqrt{h_1/h_0}$.

## Análise em duas etapas do pêndulo balístico

Em um pêndulo balístico, um projétil de massa $m$ com velocidade $v_0$ se aloja em um bloco suspenso de massa $M$ e o conjunto combinado sobe uma altura $h$. A etapa 1 (impacto) conserva apenas o momento: $m v_0 = (m + M)v_f$. A etapa 2 (subida) conserva a energia mecânica: $\frac{1}{2}(m + M)v_f^2 = (m + M)gh$, o que dá $v_0 = \frac{m + M}{m}\sqrt{2gh}$.

## Dedução

Expresse a energia cinética total pelo teorema de Koenig usando a velocidade do centro de massa $V_{\text{cm}} = (m_1 v_{1i} + m_2 v_{2i})/(m_1 + m_2)$, a massa reduzida $\mu = m_1 m_2/(m_1 + m_2)$ e a velocidade relativa $v_{\text{rel}} = v_{1} - v_{2}$:
$$K = \frac{1}{2}(m_1 + m_2)V_{\text{cm}}^2 + \frac{1}{2}\mu v_{\text{rel}}^2.$$
Como $V_{\text{cm}}$ permanece estritamente inalterada pela colisão e $|v_{\text{rel},f}| = e|v_{\text{rel},i}|$, subtrair $K_f$ de $K_i$ cancela imediatamente o termo do centro de massa:
$$\Delta K_{\text{loss}} = K_i - K_f = \frac{1}{2}\mu(1 - e^2)(v_{1i} - v_{2i})^2.$$

## Exemplo resolvido

Um vagão de carga de massa $m_1 = 4\text{ kg}$ movendo-se a $v_{1i} = 10\text{ m/s}$ atinge um vagão parado de massa $m_2 = 6\text{ kg}$ ($v_{2i} = 0$) em um impacto parcialmente inelástico com $e = 0.5$. Encontre $v_{1f}$, $v_{2f}$ e a energia cinética perdida $\Delta K_{\text{loss}}$.

Calcule as velocidades finais com $m_1 + m_2 = 10\text{ kg}$:
$$v_{1f} = \frac{(4 - 0.5 \times 6)(10)}{10} = 1\text{ m/s}, \qquad v_{2f} = \frac{4(1 + 0.5)(10)}{10} = 6\text{ m/s}.$$
Verifique o momento: $p_i = 4(10) = 40\text{ kg}\cdot\text{m/s}$, $p_f = 4(1) + 6(6) = 40\text{ kg}\cdot\text{m/s}$. Verifique a restituição: $(6 - 1)/(10 - 0) = 0.5$. Calcule a perda de energia pela massa reduzida $\mu = (4)(6)/10 = 2.4\text{ kg}$:
$$\Delta K_{\text{loss}} = \frac{1}{2}(2.4)(1 - 0.25)(10)^2 = 1.2(0.75)(100) = 90\text{ J}.$$
Verificação direta: $K_i = 200\text{ J}$, $K_f = \frac{1}{2}(4)(1) + \frac{1}{2}(6)(36) = 2 + 108 = 110\text{ J}$, diferença $90\text{ J}$.

## Casos limites e validade

Fazer $e = 1$ dá $\Delta K_{\text{loss}} = 0$ e recupera as equações da colisão elástica. Fazer $e = 0$ dá $v_{1f} = v_{2f} = V_{\text{cm}}$ e perda máxima de energia $\frac{1}{2}\mu v_{\text{rel},i}^2$. Valores $e > 1$ correspondem a impactos superelásticos (liberação de energia interna, como uma mola disparada ou uma explosão). Em materiais reais, $e$ não é uma constante estrita do material; depende fracamente da velocidade de impacto, da temperatura e da geometria.

### Erro comum

Os estudantes frequentemente igualam a energia cinética inicial da bala $\frac{1}{2}m v_0^2$ diretamente a $(m + M)gh$ em um pêndulo balístico, ignorando a enorme energia cinética dissipada quando a bala se aloja no bloco de madeira. A energia só é conservada durante a subida após o término da colisão inelástica.

## Conceitos relacionados

Esta aula se baseia em Momento linear e impulso e contrasta diretamente com Colisões elásticas em uma e duas dimensões e Análise de colisões no referencial do centro de massa.
