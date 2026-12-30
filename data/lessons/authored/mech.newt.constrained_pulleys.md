# Máquinas de Atwood e dinâmica com vínculos

Quando dois ou mais blocos estão ligados por cordas esticadas passando por polias, nenhum bloco pode acelerar por conta própria — cada um responde tanto à gravidade quanto à tração interna que impõe o vínculo da corda. George Atwood construiu seu famoso aparato de polias com duas massas em 1784 para desacelerar a queda livre por uma razão controlável $(m_2 - m_1)/(m_2 + m_1)$, de modo que a gravidade pudesse ser medida com precisão com relógios mecânicos. Hoje, as máquinas de Atwood, as mesas de meio-Atwood modificadas e os guinchos com polias móveis são o campo de provas canônico para combinar diagramas de corpo livre com vínculos cinemáticos.

## Definição

Em um sistema ideal de polias, as cordas são sem massa e inextensíveis, e as polias são sem massa e sem atrito, de modo que a tração $T \ge 0$ ($\text{N}$) é uniforme ao longo de qualquer corda contínua única. Para uma máquina de Atwood padrão, as massas $m_1 > 0$ e $m_2 > 0$ ($\text{kg}$) pendem das extremidades opostas de uma corda sobre uma polia fixa no teto, em gravidade uniforme $g > 0$ ($\text{m/s}^2$). Escolhendo $+y_1$ para cima para $m_1$ e $+y_2$ para baixo para $m_2$, alinha-se o vínculo da corda de modo que ambos compartilham uma única aceleração escalar $a = a_1 = a_2$.

## Aceleração e tração na máquina de Atwood ideal

Escrevendo a segunda lei de Newton para cada bloco suspenso ($T - m_1 g = m_1 a$ e $m_2 g - T = m_2 a$) e resolvendo simultaneamente, obtém-se
$$a = \frac{m_2 - m_1}{m_1 + m_2}g, \qquad T = \frac{2m_1 m_2}{m_1 + m_2}g.$$
Observe que a tração é a média harmônica dos dois pesos: ela sempre está estritamente entre $m_1 g$ e $m_2 g$ sempre que $m_1 \neq m_2$, puxando a massa mais leve para cima enquanto desacelera a descida da massa mais pesada.

## Máquina de Atwood modificada em planos horizontal e inclinado

Quando o bloco $m_1$ desliza sobre uma mesa horizontal (com coeficiente de atrito cinético $\mu_k$, ou lisa se $\mu_k = 0$) e se conecta por uma polia de canto à massa suspensa $m_2$, a corda impõe magnitudes de aceleração iguais $a$ para ambos os blocos:
$$a = \frac{m_2 - \mu_k m_1}{m_1 + m_2}g \quad (\text{para } m_2 > \mu_s m_1), \qquad T = m_2(g - a) = \frac{m_1 m_2 (1 + \mu_k)}{m_1 + m_2}g.$$
Se $m_1$ estiver apoiado em uma rampa sem atrito de ângulo $\theta$, o termo motriz passa a ser $(m_2 - m_1\sin\theta)g/(m_1 + m_2)$.

## Polias móveis com acelerações desiguais

Quando uma única corda envolve uma polia móvel que carrega a massa $m_2$ enquanto sua outra extremidade se prende à massa $m_1$ (vínculo $y_1 + 2y_2 = L_{\text{ef}}$), as acelerações satisfazem $a_1 = -2a_2$, enquanto a polia móvel sem massa impõe um equilíbrio de forças de $2T$ para cima sobre $m_2$ contra $T$ para cima sobre $m_1$. Combinando a segunda lei de Newton em ambos os blocos com a razão cinemática de 2:1, resolvem-se diretamente as duas acelerações e $T$.

## Dedução

Para a máquina de Atwood padrão com $m_2 > m_1$, tome $+y$ para cima em $m_1$ e para baixo em $m_2$. As duas equações de movimento são
$$T - m_1 g = m_1 a, \qquad m_2 g - T = m_2 a.$$
Somando-as, elimina-se $T$: $(m_2 - m_1)g = (m_1 + m_2)a \implies a = g(m_2 - m_1)/(m_1 + m_2)$. Substituindo $a$ de volta na primeira equação, obtém-se
$$T = m_1(g + a) = m_1 g\left(1 + \frac{m_2 - m_1}{m_1 + m_2}\right) = \frac{2m_1 m_2}{m_1 + m_2}g.$$
O suporte no teto deve equilibrar dois segmentos de corda puxando para baixo, de modo que o gancho do teto suporta $F_{\text{gancho}} = 2T = 4m_1 m_2 g/(m_1 + m_2) \le (m_1 + m_2)g$.

## Exemplo resolvido

Uma máquina de Atwood ideal suspende $m_1 = 3\text{ kg}$ e $m_2 = 7\text{ kg}$ sobre uma polia sem atrito e sem massa com $g = 10\text{ m/s}^2$. Encontre a magnitude da aceleração $a$, a tração na corda $T$ e a força para cima suportada pelo gancho do teto.

Calcule a aceleração:
$$a = \frac{m_2 - m_1}{m_1 + m_2}g = \frac{7 - 3}{3 + 7}(10\text{ m/s}^2) = \frac{4}{10}(10) = 4\text{ m/s}^2.$$
Calcule a tração:
$$T = \frac{2m_1 m_2}{m_1 + m_2}g = \frac{2(3)(7)}{10}(10) = 42\text{ N}.$$
Verifique com cada bloco separadamente: para $m_1$, $T - m_1 g = 42 - 30 = 12 = 3(4)\text{ N}$; para $m_2$, $m_2 g - T = 70 - 42 = 28 = 7(4)\text{ N}$. O gancho do teto suporta $2T = 84\text{ N}$, que é estritamente menor que o peso total estático $(3 + 7)(10) = 100\text{ N}$, porque o centro de massa do sistema acelera para baixo.

## Casos limites e validade

Quando $m_1 = m_2 = m$, $a = 0$, $T = mg$ e $F_{\text{gancho}} = 2mg$. Quando $m_2 \gg m_1$, $a \to g$ (queda livre de $m_2$) e $T \to 2m_1 g$ (o dobro do peso do bloco mais leve, já que $m_1$ acelera para cima a $g$). Se a polia tiver inércia rotacional $I$ e raio $R$ não desprezíveis, as duas trações serão diferentes ($T_2 - T_1 = I a / R^2$), acrescentando uma massa efetiva $I/R^2$ ao denominador de $a$.

### Erro comum

Os estudantes frequentemente igualam a tração em uma máquina de Atwood modificada ao peso suspenso $T = m_2 g$. Se $T$ fosse igual a $m_2 g$, o bloco suspenso teria força resultante nula e jamais poderia acelerar para baixo! Sempre que $m_2$ acelera para baixo com $a > 0$, a tração é estritamente menor: $T = m_2(g - a) < m_2 g$.

## Conceitos relacionados

Esta aula se baseia em Diagramas de corpo livre e decomposição de forças e em Vínculos cinemáticos e graus de liberdade. Ela se conecta diretamente a Rotação de corpos rígidos e rolamento sem deslizamento e à Mecânica lagrangiana para sistemas físicos.
