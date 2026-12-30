# Coordenadas cíclicas e leis de conservação físicas

Por que o momento linear, o momento angular e a energia se conservam em todos os cantos da física? O teorema de Emmy Noether revela a resposta profunda: toda simetria contínua da lagrangiana gera uma lei de conservação exata. Sempre que uma coordenada generalizada $q_k$ não aparece explicitamente em $L$ (uma coordenada cíclica ou ignorável), seu momento conjugado $p_k$ é automaticamente conservado — reduzindo imediatamente a dimensionalidade do problema e expondo vínculos profundos entre a geometria do espaço-tempo e a dinâmica.

## Definição

Uma coordenada generalizada $q_k$ é cíclica (ou ignorável) se $\partial L / \partial q_k = 0$ identicamente, ainda que $\dot{q}_k$ apareça em $L$. Seu momento canônico conjugado é $p_k = \partial L / \partial \dot{q}_k$. A função de energia de Jacobi (hamiltoniana nas variáveis $(q, \dot{q})$, em joules) é
$$h(q, \dot{q}, t) = \sum_{j=1}^{n} \dot{q}_j\frac{\partial L}{\partial \dot{q}_j} - L.$$
Quando $\partial L / \partial t = 0$ (simetria de translação temporal), $h$ é estritamente conservada ($dh/dt = 0$).

## Coordenadas cíclicas e conservação do momento conjugado

A partir da equação de Euler-Lagrange $\frac{d}{dt}(\partial L/\partial \dot{q}_k) = \partial L/\partial q_k = 0$, toda coordenada cíclica fornece uma integral primeira exata $p_k = \partial L/\partial \dot{q}_k = \text{const}$. A simetria de translação espacial ($x$ cíclica) conserva o momento linear $p_x$; a simetria de rotação em torno de um eixo ($\theta$ cíclica) conserva o momento angular $p_\theta = m r^2\dot{\theta}$ (ou $(m_1 r_1^2 + I)\dot{\theta}$).

## Simetria de translação temporal e a integral de energia de Jacobi

Sempre que $L$ não tem dependência temporal explícita ($\partial L/\partial t = 0$), $h = \sum_j \dot{q}_j p_j - L$ é conservada. Se $T$ é uma função quadrática homogênea de $\dot{q}$ (vínculos esclerônomos) e $U$ não depende das velocidades, o teorema da função homogênea de Euler fornece $\sum_j \dot{q}_j(\partial T/\partial \dot{q}_j) = 2T$, de modo que $h = 2T - (T - U) = T + U = E$. Para uma conta em um arame que gira com velocidade angular constante ($\dot{\Omega} = 0$), $h = \frac{1}{2}m\dot{r}^2 + U - \frac{1}{2}m\Omega^2 r^2$ é conservada, ainda que a energia mecânica no referencial do laboratório $T + U$ NÃO seja!

## Teorema de Noether e geradores de simetria contínua

Sob uma simetria infinitesimal contínua $q_j \to q_j + \epsilon\eta_j(q)$ que deixa $L$ invariante ($\delta L = 0$), o teorema de Noether fornece a carga conservada
$$Q_{\text{Noether}} = \sum_{j=1}^{n} \frac{\partial L}{\partial \dot{q}_j}\eta_j(q) = \text{const}.$$
Por exemplo, uma simetria helicoidal $z \to z + \epsilon a$, $\phi \to \phi + \epsilon$ conserva o momento helicoidal combinado $a p_z + p_\phi$, mesmo quando nem $p_z$ nem $p_\phi$ se conservam isoladamente.

## Dedução

Calcule a derivada total em relação ao tempo de $h = \sum_j \dot{q}_j (\partial L/\partial \dot{q}_j) - L$:
$$\frac{dh}{dt} = \sum_j \ddot{q}_j\frac{\partial L}{\partial \dot{q}_j} + \sum_j \dot{q}_j\frac{d}{dt}\!\left(\frac{\partial L}{\partial \dot{q}_j}\right) - \sum_j \frac{\partial L}{\partial q_j}\dot{q}_j - \sum_j \frac{\partial L}{\partial \dot{q}_j}\ddot{q}_j - \frac{\partial L}{\partial t}.$$
A primeira e a quarta somas se cancelam identicamente. Substituindo $\frac{d}{dt}(\partial L/\partial \dot{q}_j)$ por $\partial L/\partial q_j$ pelas equações de Euler-Lagrange, a segunda e a terceira somas se cancelam, restando
$$\frac{dh}{dt} = -\frac{\partial L}{\partial t}.$$
Assim, $\partial L/\partial t = 0 \implies dh/dt = 0$.

## Exemplo resolvido

Uma partícula de massa $m = 2\text{ kg}$ se move sobre a superfície sem atrito de um cilindro vertical de raio $R = 3\text{ m}$ sob um potencial helicoidal $U(\phi, z) = c(z - 2\phi)$ (de modo que $L = \frac{1}{2}m(R^2\dot{\phi}^2 + \dot{z}^2) - c(z - 2\phi)$). Em $t = 0$, $\dot{\phi}_0 = 4\text{ rad/s}$ e $\dot{z}_0 = 5\text{ m/s}$. Identifique a simetria contínua, calcule a carga de Noether conservada $Q$ e encontre $\dot{\phi}$ em um instante posterior quando $\dot{z} = 14\text{ m/s}$.

Deslocando $\phi \to \phi + \epsilon$ e $z \to z + 2\epsilon$, a expressão $z - 2\phi$ e $L$ permanecem estritamente invariantes, logo $\eta_\phi = 1$ e $\eta_z = 2$. Calcule os momentos canônicos: $p_\phi = m R^2\dot{\phi} = 2(9)\dot{\phi} = 18\dot{\phi}$ e $p_z = m\dot{z} = 2\dot{z}$. A carga de Noether conservada é
$$Q = p_\phi(1) + p_z(2) = 18\dot{\phi} + 4\dot{z}.$$
Em $t = 0$, $Q = 18(4) + 4(5) = 72 + 20 = 92\text{ kg}\cdot\text{m}^2/\text{s}$. Quando $\dot{z} = 14\text{ m/s}$, $18\dot{\phi} + 4(14) = 92 \implies 18\dot{\phi} = 36 \implies \dot{\phi} = 2\text{ rad/s}$.

## Casos limites e validade

Se $c = 0$ (cilindro livre), tanto $\phi$ quanto $z$ são independentemente cíclicas, conservando $p_\phi$ e $p_z$ separadamente. Quando $L$ depende explicitamente de $t$ (como um pêndulo cujo comprimento $\ell(t)$ está sendo encurtado manualmente), $\partial L/\partial t \neq 0$ e $h$ NÃO é conservada. Observe que o momento canônico $p_j$ não é igual ao momento mecânico $m\dot{x}_j$ na presença de potenciais magnéticos dependentes da velocidade ($p_x = m\dot{x} + q A_x$).

### Erro comum

Os estudantes frequentemente supõem que $h = T + U$ vale sempre que $\partial L/\partial t = 0$. Sempre que os vínculos se movem de forma constante no tempo (como uma conta em um arame que gira com $\Omega$ constante), $T$ contém um termo independente de $\dot{q}$, de modo que $h = T_2 - T_0 + U \neq T + U$: $h$ é conservada enquanto a energia no referencial do laboratório $T + U$ varia!

## Conceitos relacionados

Esta aula se baseia na mecânica lagrangiana para sistemas físicos e no teorema de Noether. Ela se conecta diretamente à dinâmica hamiltoniana e ao espaço de fase e à redução de forças centrais e potencial efetivo.
