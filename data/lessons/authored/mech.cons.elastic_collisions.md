# Colisões elásticas em uma e duas dimensões

Bolas de sinuca estalando sobre o feltro, esferas de aço em um pêndulo de Newton e moléculas de gás ideal ricocheteando em um recipiente exemplificam colisões elásticas: interações breves nas quais tanto o momento linear total quanto a energia cinética mecânica total são conservados. Combinar a equação do momento linear com a equação quadrática da energia determina de modo único ambas as velocidades finais em uma dimensão e impõe restrições geométricas marcantes — como o famoso ângulo de abertura de $90^\circ$ para colisões oblíquas entre massas iguais — em duas dimensões.

## Definição

Uma colisão isolada entre dois corpos de massas $m_1, m_2 > 0$ ($\text{kg}$) com velocidades iniciais $\mathbf{v}_{1i}, \mathbf{v}_{2i}$ e velocidades finais $\mathbf{v}_{1f}, \mathbf{v}_{2f}$ ($\text{m/s}$) é elástica se tanto o momento linear total ($\text{kg}\cdot\text{m/s}$) quanto a energia cinética total ($\text{J}$) forem conservados:
$$m_1\mathbf{v}_{1i} + m_2\mathbf{v}_{2i} = m_1\mathbf{v}_{1f} + m_2\mathbf{v}_{2f}, \qquad \frac{1}{2}m_1 v_{1i}^2 + \frac{1}{2}m_2 v_{2i}^2 = \frac{1}{2}m_1 v_{1f}^2 + \frac{1}{2}m_2 v_{2f}^2.$$

## Inversão da velocidade relativa em impactos elásticos unidimensionais

Em uma dimensão, dividir a equação de conservação da energia cinética pela equação de conservação do momento fornece um atalho linear: a velocidade relativa de afastamento é igual ao negativo da velocidade relativa de aproximação,
$$v_{1i} - v_{2i} = -(v_{1f} - v_{2f}) \iff v_{1i} + v_{1f} = v_{2i} + v_{2f}.$$
Resolver esse par linear evita completamente as equações quadráticas.

## Velocidades finais unidimensionais em forma fechada e limites de massa

Resolver a conservação do momento juntamente com a inversão da velocidade relativa fornece as velocidades finais exatas:
$$v_{1f} = \frac{m_1 - m_2}{m_1 + m_2}v_{1i} + \frac{2m_2}{m_1 + m_2}v_{2i}, \qquad v_{2f} = \frac{2m_1}{m_1 + m_2}v_{1i} + \frac{m_2 - m_1}{m_1 + m_2}v_{2i}.$$
Quando $m_2$ parte do repouso ($v_{2i} = 0$), a fração da energia cinética transferida para $m_2$ é $4m_1 m_2/(m_1 + m_2)^2$, que atinge o máximo de $100\%$ quando $m_1 = m_2$.

## Colisões elásticas oblíquas em duas dimensões

Em 2D, conservar $p_x$, $p_y$ e $K$ fornece três equações escalares para quatro componentes de velocidade final, de modo que especificar um ângulo de espalhamento determina as velocidades e o ângulo restantes. Quando duas massas iguais ($m_1 = m_2$) colidem elasticamente com $m_2$ inicialmente em repouso, $\mathbf{v}_{1i} = \mathbf{v}_{1f} + \mathbf{v}_{2f}$ e $v_{1i}^2 = v_{1f}^2 + v_{2f}^2$, o que força $\mathbf{v}_{1f}\cdot\mathbf{v}_{2f} = 0$: as trajetórias de saída se separam exatamente a $90^\circ$ sempre que nenhuma das velocidades finais se anula.

## Dedução

Em 1D, reescreva a conservação do momento como $m_1(v_{1i} - v_{1f}) = m_2(v_{2f} - v_{2i})$ e a conservação da energia cinética (multiplicando por 2) como
$$m_1(v_{1i} - v_{1f})(v_{1i} + v_{1f}) = m_2(v_{2f} - v_{2i})(v_{2f} + v_{2i}).$$
Para qualquer colisão não trivial ($v_{1f} \neq v_{1i}$), divida a segunda identidade pela primeira para obter $v_{1i} + v_{1f} = v_{2i} + v_{2f}$, logo $v_{2f} = v_{1i} + v_{1f} - v_{2i}$. Substituindo em $m_1 v_{1f} + m_2 v_{2f} = m_1 v_{1i} + m_2 v_{2i}$ obtém-se $(m_1 + m_2)v_{1f} = (m_1 - m_2)v_{1i} + 2m_2 v_{2i}$, estabelecendo as fórmulas unidimensionais em forma fechada.

## Exemplo resolvido

Um carrinho de massa $m_1 = 2\text{ kg}$ desloca-se a $v_{1i} = 9\text{ m/s}$ ao longo de um trilho de ar sem atrito e colide frontalmente de forma elástica com um carrinho de massa $m_2 = 4\text{ kg}$ inicialmente em repouso ($v_{2i} = 0$). Calcule $v_{1f}$, $v_{2f}$ e verifique a conservação da energia cinética total.

Aplique as fórmulas elásticas unidimensionais com $m_1 + m_2 = 6\text{ kg}$:
$$v_{1f} = \frac{2 - 4}{6}(9) = -3\text{ m/s}, \qquad v_{2f} = \frac{2(2)}{6}(9) = +6\text{ m/s}.$$
Verifique o momento: $p_i = 2(9) = 18\text{ kg}\cdot\text{m/s}$, $p_f = 2(-3) + 4(6) = -6 + 24 = 18\text{ kg}\cdot\text{m/s}$. Verifique a energia cinética: $K_i = \frac{1}{2}(2)(81) = 81\text{ J}$, $K_f = \frac{1}{2}(2)(9) + \frac{1}{2}(4)(36) = 9 + 72 = 81\text{ J}$. Verifique a velocidade relativa: $v_{2f} - v_{1f} = 6 - (-3) = 9 = v_{1i} - v_{2i}$.

## Casos limites e validade

Quando $m_1 = m_2$, os carrinhos trocam de velocidades de forma limpa ($v_{1f} = v_{2i}$, $v_{2f} = v_{1i}$). Quando $m_2 \gg m_1$ com $v_{2i} = 0$ (bola de pingue-pongue atingindo uma parede), $v_{1f} \to -v_{1i}$ e $v_{2f} \to 0$. Quando $m_1 \gg m_2$ com $v_{2i} = 0$ (bola de boliche atingindo um pino), $v_{1f} \to v_{1i}$ e $v_{2f} \to 2v_{1i}$. Impactos macroscópicos reais sempre perdem alguma energia na forma de som e deformação, de modo que a elasticidade pura é uma idealização melhor satisfeita por esferas de aço temperado ou por espalhamento atômico abaixo dos limiares de excitação.

### Erro comum

Os estudantes frequentemente fazem $v_{2f} = v_{1i}$ quando um corpo muito pesado atinge um alvo minúsculo em repouso, esquecendo que a inversão da velocidade relativa elástica lança o alvo leve para a frente a quase o dobro da velocidade do corpo que o atinge ($v_{2f} \approx 2v_{1i}$).

## Conceitos relacionados

Esta aula baseia-se em Momento linear e impulso e em Conservação da energia mecânica e pontos de retorno. Ela dá suporte direto à Análise de colisões no referencial do centro de massa e à Teoria cinética da pressão e da temperatura do gás ideal.
