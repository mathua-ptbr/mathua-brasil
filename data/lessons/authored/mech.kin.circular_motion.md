# Movimento circular uniforme e não uniforme

Um satélite orbitando um planeta, um carro fazendo uma curva em uma rodovia e um ponto em uma pá de turbina girando se movem todos ao longo de trajetórias circulares. Mesmo quando o módulo da velocidade permanece completamente constante, o vetor velocidade gira continuamente para dentro, o que exige uma aceleração centrípeta não nula dirigida para o centro. Quando a própria taxa de rotação varia, uma aceleração tangencial adicional atua ao longo da circunferência. A cinemática circular introduz posição angular, velocidade angular e aceleração angular, de modo que o movimento de rotação pode ser descrito de forma clara em termos do raio e do ângulo.

## Definição

Considere uma partícula restrita a uma circunferência de raio constante $R > 0$ ($\text{m}$, dimensão $[L]$) centrada na origem no plano $xy$. Sua posição angular $\theta(t)$ é medida no sentido anti-horário a partir do semieixo $x$ positivo, em radianos (adimensional). A velocidade angular é $\omega = d\theta/dt$ ($\text{rad/s}$, dimensão $[T]^{-1}$) e a aceleração angular é $\alpha = d\omega/dt = d^2\theta/dt^2$ ($\text{rad/s}^2$, dimensão $[T]^{-2}$). O comprimento de arco ao longo da circunferência é $s = R\theta$, a velocidade linear é $v = R|\omega|$, a aceleração tangencial é $a_t = R\alpha$ e a aceleração centrípeta (radial) dirigida para dentro tem módulo $a_c = v^2/R = \omega^2 R$ ($\text{m/s}^2$).

## Cinemática angular e relações entre grandezas lineares e angulares

Para o movimento circular uniforme ($\omega = \text{const}$, $\alpha = 0$), o período $T = 2\pi/|\omega|$ é o tempo por revolução e a frequência é $f = 1/T = |\omega|/(2\pi)$ em hertz ($\text{Hz} = \text{s}^{-1}$). Sob aceleração angular constante $\alpha$, as variáveis angulares obedecem a análogos exatos da cinemática linear unidimensional:
$$\omega(t) = \omega_0 + \alpha t, \qquad \theta(t) = \theta_0 + \omega_0 t + \frac{1}{2}\alpha t^2, \qquad \omega^2 = \omega_0^2 + 2\alpha\Delta\theta.$$

## Aceleração centrípeta no movimento circular uniforme

Com velocidade de módulo constante $v$, o vetor velocidade gira de um ângulo $\Delta\theta = \omega\Delta t$ sem alterar seu comprimento. Sua variação aponta para o centro da circunferência com módulo $a_c = v^2/R = \omega^2 R$. Dobrar a velocidade com raio fixo quadruplica a aceleração centrípeta necessária, enquanto dobrar o raio com velocidade linear fixa a reduz à metade.

## Movimento circular não uniforme e aceleração total

Quando a partícula acelera ou desacelera ao longo da circunferência, a aceleração se decompõe em duas partes ortogonais: a aceleração tangencial $\mathbf{a}_t = R\alpha\hat{\boldsymbol{\theta}}$ (que altera o módulo da velocidade) e a aceleração centrípeta $\mathbf{a}_c = -\omega^2 R\hat{\mathbf{r}}$ (que altera a direção). Como $\hat{\mathbf{r}} \perp \hat{\boldsymbol{\theta}}$, o módulo da aceleração total é
$$a = \sqrt{a_t^2 + a_c^2} = R\sqrt{\alpha^2 + \omega^4}.$$

## Dedução

Escreva o vetor posição como $\mathbf{r}(t) = R\cos\theta(t)\,\hat{\mathbf{i}} + R\sin\theta(t)\,\hat{\mathbf{j}}$. Derive usando a regra da cadeia com $\dot{\theta} = \omega$:
$$\mathbf{v}(t) = \dot{\mathbf{r}} = R\omega(-\sin\theta\,\hat{\mathbf{i}} + \cos\theta\,\hat{\mathbf{j}}) = R\omega\hat{\boldsymbol{\theta}}.$$
Observe que $\mathbf{r}\cdot\mathbf{v} = 0$, confirmando que a velocidade é tangente à circunferência. Derivando uma segunda vez com as regras do produto e da cadeia, obtém-se:
$$\mathbf{a}(t) = \dot{\mathbf{v}} = R\alpha(-\sin\theta\,\hat{\mathbf{i}} + \cos\theta\,\hat{\mathbf{j}}) - R\omega^2(\cos\theta\,\hat{\mathbf{i}} + \sin\theta\,\hat{\mathbf{j}}) = R\alpha\hat{\boldsymbol{\theta}} - R\omega^2\hat{\mathbf{r}}.$$
Os dois vetores unitários ortogonais separam diretamente a aceleração tangencial $R\alpha$ da aceleração centrípeta dirigida para dentro $R\omega^2 = v^2/R$.

## Exemplo resolvido

Um rotor de centrífuga de raio $R = 0,5\text{ m}$ acelera uniformemente a partir do repouso com $\alpha = 6\text{ rad/s}^2$. Determine a velocidade angular, a aceleração tangencial, a aceleração centrípeta e o módulo da aceleração total de uma amostra na borda em $t = 2\text{ s}$.

Em $t = 2\text{ s}$, $\omega = 0 + (6\text{ rad/s}^2)(2\text{ s}) = 12\text{ rad/s}$. A aceleração tangencial é $a_t = R\alpha = (0,5\text{ m})(6\text{ rad/s}^2) = 3\text{ m/s}^2$. A aceleração centrípeta é $a_c = R\omega^2 = (0,5\text{ m})(12\text{ rad/s})^2 = 72\text{ m/s}^2$. Atenção: verifique as unidades: radianos são adimensionais, então $\text{m}\cdot\text{s}^{-2} = \text{m/s}^2$. O módulo da aceleração total é $a = \sqrt{3^2 + 72^2} = \sqrt{9 + 5184} = \sqrt{5193} \approx 72,06\text{ m/s}^2$.

## Casos limites e validade

Quando $\alpha = 0$, $a_t = 0$ e a aceleração é puramente centrípeta com $a = v^2/R$. Quando $R \to \infty$ com $v$ fixo, $a_c = v^2/R \to 0$, recuperando o movimento retilíneo. Se o raio varia com o tempo ($\dot{R} \neq 0$), a trajetória deixa de ser circular e é necessária a cinemática polar completa, com velocidade radial e termos cruzados do tipo Coriolis.

### Erro comum

Os estudantes às vezes afirmam que um objeto que se move com velocidade de módulo constante em uma circunferência tem aceleração nula, ou tratam a "força centrípeta" como uma interação física separada adicionada ao diagrama de corpo livre. A aceleração centrípeta é puramente uma consequência cinemática do movimento curvo; forças reais como tração, gravidade ou atrito fornecem a força resultante dirigida para dentro $mv^2/R$ necessária.

## Conceitos relacionados

Esta aula se apoia em Posição, deslocamento e velocidade em mecânica e em Derivadas de seno e cosseno. Ela leva diretamente a Velocidade em coordenadas polares e cilíndricas, Componentes tangencial e normal da aceleração e Força magnética de Lorentz e movimento em cíclotron.
