# Pares ação-reação e a terceira lei de Newton

As forças na natureza nunca existem isoladamente; todo empurrão ou puxão físico é uma interação mútua entre dois corpos distintos. Quando o tênis de um velocista empurra para trás contra a pista, a pista empurra para frente sobre o tênis com exatamente a mesma intensidade no exato mesmo instante. A terceira lei de Newton impõe essa simetria às forças de contato, à tração e à gravitação, garantindo que as interações internas se cancelem de forma limpa em pares quando analisamos sistemas de muitas partículas e estabelecendo as bases para a conservação do momento linear.

## Definição

Para quaisquer dois corpos $A$ e $B$ que interagem mutuamente, seja $\mathbf{F}_{A \text{ on } B}$ a força exercida por $A$ sobre $B$ ($\text{N} = \text{kg}\cdot\text{m/s}^2$, dimensão $[M][L][T]^{-2}$). A terceira lei de Newton afirma:
$$\mathbf{F}_{A \text{ on } B} = -\mathbf{F}_{B \text{ on } A}.$$
As duas forças têm intensidade idêntica ($\|\mathbf{F}_{A \text{ on } B}\| = \|\mathbf{F}_{B \text{ on } A}\|$), sentidos opostos, mesmo tipo físico de interação (ambas normais, ambas gravitacionais, ambas eletrostáticas) e atuam sobre dois corpos diferentes. A forma forte acrescenta que ambas as forças estão ao longo da linha que une as duas partículas.

## Forças de contato iguais e opostas em blocos acoplados

Considere dois blocos de massas $m_1$ e $m_2$ empurrados sobre um piso horizontal sem atrito por uma força horizontal externa $F$ aplicada a $m_1$. Ambos os blocos se movem juntos com aceleração comum $a = F/(m_1 + m_2)$. A força de contato interna $F_{12}$ exercida pelo bloco 1 sobre o bloco 2 acelera apenas o bloco 2:
$$F_{12} = m_2 a = \frac{m_2}{m_1 + m_2}F,$$
e, pela terceira lei de Newton, o bloco 2 empurra de volta o bloco 1 com $F_{21} = -F_{12}$. Observe que empurrar o mesmo par pelo lado oposto ($F$ aplicada a $m_2$) muda a intensidade da força de contato para $m_1 F/(m_1 + m_2)$, a menos que $m_1 = m_2$.

## Acelerações de recuo e proporção entre massas

Quando dois corpos isolados de massas $m_1$ e $m_2$ exercem uma força mútua $F$ um sobre o outro (como um astronauta se afastando de uma espaçonave ou dois carrinhos separados por uma mola comprimida), suas acelerações têm sentidos opostos e intensidades inversamente proporcionais às suas massas:
$$|a_1| = \frac{F}{m_1}, \qquad |a_2| = \frac{F}{m_2}, \qquad \frac{|a_1|}{|a_2|} = \frac{m_2}{m_1}.$$
O corpo mais leve acelera muito mais intensamente, ainda que ambos experimentem exatamente a mesma intensidade de força.

## Distinguir pares da terceira lei de forças de equilíbrio

Duas forças que atuam sobre o mesmo corpo nunca podem formar um par da terceira lei de Newton, mesmo quando são iguais e opostas. Para um livro apoiado sobre uma mesa, a gravidade da Terra para baixo sobre o livro e a força normal da mesa para cima sobre o livro se equilibram pela primeira lei de Newton (equilíbrio sobre um único corpo). O parceiro da terceira lei da gravidade da Terra para baixo sobre o livro é a atração gravitacional do livro para cima sobre a Terra; o parceiro da força normal da mesa para cima sobre o livro é o empurrão normal do livro para baixo sobre a mesa.

## Dedução

Escreva a segunda lei de Newton para cada um de dois blocos em contato ao longo do eixo $+x$ quando uma força externa $F$ atua sobre $m_1$ em uma superfície sem atrito:
$$m_1 a = F + F_{21}, \qquad m_2 a = F_{12}.$$
Invocando a terceira lei de Newton $F_{21} = -F_{12}$ e somando as duas equações, o par de contato interno se cancela identicamente:
$$(m_1 + m_2)a = F + F_{21} + F_{12} = F \implies a = \frac{F}{m_1 + m_2}.$$
Substituindo $a$ de volta na equação de $m_2$, obtém-se imediatamente $F_{12} = m_2 F/(m_1 + m_2)$, e verificar $m_1$ confirma $F - F_{12} = m_1 F/(m_1 + m_2) = m_1 a$.

## Exemplo resolvido

Três caixotes de massas $m_1 = 4\text{ kg}$, $m_2 = 6\text{ kg}$ e $m_3 = 10\text{ kg}$ estão em contato, em linha, sobre um piso horizontal liso de um armazém ($+x$ para a direita). Um trabalhador aplica uma força horizontal $F = 80\text{ N}$ à face esquerda do caixote 1. Determine a aceleração comum e a força de contato entre o caixote 2 e o caixote 3.

Trate os três caixotes juntos como um único sistema de massa total $M = 4 + 6 + 10 = 20\text{ kg}$. Como as forças de contato internas se cancelam em pares ação-reação,
$$a = \frac{F}{M} = \frac{80\text{ N}}{20\text{ kg}} = 4\text{ m/s}^2.$$
Isole apenas o caixote 3: a única força horizontal que atua sobre ele é a força de contato para frente $F_{23}$ exercida pelo caixote 2, logo
$$F_{23} = m_3 a = (10\text{ kg})(4\text{ m/s}^2) = 40\text{ N}.$$
Pela terceira lei de Newton, o caixote 3 empurra para trás o caixote 2 com $F_{32} = -40\text{ N}$. Verificação dimensional: $\text{kg}\cdot\text{m/s}^2 = \text{N}$.

## Casos-limite e validade

Se $m_2 \to 0$ em um trem de dois blocos empurrado em $m_1$, a força de contato $F_{12} = m_2 F/(m_1 + m_2) \to 0$, pois um segundo bloco sem massa não precisa de força para acelerar. Se $m_2 \gg m_1$, $F_{12} \to F$, pois quase todo o empurrão deve se transmitir através de $m_1$ para mover $m_2$. A terceira lei de Newton para ação à distância instantânea falha na eletrodinâmica com cargas em movimento, em que os próprios campos eletromagnéticos carregam momento e restauram a conservação global do momento.

### Erro comum

Os estudantes frequentemente argumentam que, se ação e reação são iguais e opostas, elas deveriam se cancelar, de modo que nada poderia jamais acelerar. Ação e reação nunca se cancelam na equação de movimento de um único corpo, porque atuam sobre dois objetos separados; apenas as forças que atuam sobre o mesmo corpo aparecem no diagrama de corpo livre desse corpo.

## Conceitos relacionados

Esta aula se baseia na segunda lei de Newton e na equação de movimento. Ela fundamenta o Centro de massa de sistemas de partículas, Forças internas e dinâmica de muitas partículas e Momento linear e impulso.
