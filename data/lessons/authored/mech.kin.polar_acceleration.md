# Aceleração em coordenadas polares e cilíndricas

Derivar o vetor velocidade polar uma segunda vez revela dois termos cinemáticos sutis que nunca aparecem em coordenadas cartesianas: o termo centrípeto dirigido para dentro $-r\dot{\theta}^2\hat{\mathbf{r}}$ e o termo de acoplamento transversal $2\dot{r}\dot{\theta}\hat{\boldsymbol{\theta}}$, conhecido na linguagem de referenciais girantes como aceleração de Coriolis. Ambos surgem puramente porque os vetores de base $\hat{\mathbf{r}}$ e $\hat{\boldsymbol{\theta}}$ giram com a partícula. Dominar a aceleração polar é essencial para analisar órbitas planetárias, contas em hastes girantes e movimento vinculado em geometria cilíndrica.

## Definição

Em coordenadas cilíndricas $(r, \theta, z)$ com base ortonormal local $(\hat{\mathbf{r}}, \hat{\boldsymbol{\theta}}, \hat{\mathbf{z}})$, o vetor aceleração $\mathbf{a} = d\mathbf{v}/dt = a_r\hat{\mathbf{r}} + a_\theta\hat{\boldsymbol{\theta}} + a_z\hat{\mathbf{z}}$ tem dimensão $[L][T]^{-2}$ e unidade SI $\text{m/s}^2$. Aqui $r \ge 0$ é a distância radial ($\text{m}$), $\dot{r}$ é a velocidade radial ($\text{m/s}$), $\ddot{r}$ é a segunda derivada de $r$ em relação ao tempo ($\text{m/s}^2$), $\dot{\theta}$ é a velocidade angular ($\text{rad/s}$), $\ddot{\theta}$ é a aceleração angular ($\text{rad/s}^2$) e $\ddot{z}$ é a aceleração axial ($\text{m/s}^2$). As direções radial para fora e azimutal no sentido anti-horário são positivas.

## Aceleração radial e acoplamento centrípeto

A componente radial da aceleração é
$$a_r = \ddot{r} - r\dot{\theta}^2.$$
Mesmo quando $r$ é constante ($\ddot{r} = 0$), uma velocidade angular não nula produz uma aceleração radial dirigida para dentro $-r\dot{\theta}^2$. Por outro lado, uma partícula que se move ao longo de uma reta que não passa pela origem tem $\mathbf{a} = \mathbf{0}$, logo $\ddot{r} = r\dot{\theta}^2 > 0$: a coordenada radial acelera para fora para cancelar o termo centrípeto.

## Aceleração transversal e o termo de Coriolis

A componente azimutal (transversal) da aceleração é
$$a_\theta = r\ddot{\theta} + 2\dot{r}\dot{\theta}.$$
O primeiro termo $r\ddot{\theta}$ reflete a aceleração angular a raio fixo. O segundo termo $2\dot{r}\dot{\theta}$ tem duas contribuições iguais: uma proveniente do raio variável multiplicando $\dot{\theta}$ à medida que a partícula se move para um círculo transversal mais rápido ou mais lento, e outra proveniente do vetor velocidade radial girante $\dot{r}\hat{\mathbf{r}}$ que se transforma na direção $\hat{\boldsymbol{\theta}}$. Observe a identidade $r a_\theta = \frac{d}{dt}(r^2\dot{\theta})$, que conecta diretamente força transversal nula à conservação do momento angular.

## Módulo da aceleração cilíndrica e movimentos especiais

Combinando as três componentes ortogonais obtém-se a aceleração cilíndrica completa:
$$\mathbf{a} = (\ddot{r} - r\dot{\theta}^2)\hat{\mathbf{r}} + (r\ddot{\theta} + 2\dot{r}\dot{\theta})\hat{\boldsymbol{\theta}} + \ddot{z}\hat{\mathbf{z}},$$
com módulo total $a = \sqrt{a_r^2 + a_\theta^2 + a_z^2}$.

## Dedução

Parta de $\mathbf{v} = \dot{r}\hat{\mathbf{r}} + r\dot{\theta}\hat{\boldsymbol{\theta}} + \dot{z}\hat{\mathbf{z}}$ e derive em relação ao tempo usando $\dot{\hat{\mathbf{r}}} = \dot{\theta}\hat{\boldsymbol{\theta}}$, $\dot{\hat{\boldsymbol{\theta}}} = -\dot{\theta}\hat{\mathbf{r}}$ e $\dot{\hat{\mathbf{z}}} = \mathbf{0}$:
$$\mathbf{a} = \ddot{r}\hat{\mathbf{r}} + \dot{r}(\dot{\theta}\hat{\boldsymbol{\theta}}) + \dot{r}\dot{\theta}\hat{\boldsymbol{\theta}} + r\ddot{\theta}\hat{\boldsymbol{\theta}} + r\dot{\theta}(-\dot{\theta}\hat{\mathbf{r}}) + \ddot{z}\hat{\mathbf{z}}.$$
Agrupando os coeficientes de $\hat{\mathbf{r}}$, $\hat{\boldsymbol{\theta}}$ e $\hat{\mathbf{z}}$ obtém-se
$$\mathbf{a} = (\ddot{r} - r\dot{\theta}^2)\hat{\mathbf{r}} + (r\ddot{\theta} + 2\dot{r}\dot{\theta})\hat{\boldsymbol{\theta}} + \ddot{z}\hat{\mathbf{z}}.$$

## Exemplo resolvido

Um braço robótico se estende radialmente enquanto gira em um plano horizontal ($\ddot{z} = 0$). Em um dado instante, $r = 2\text{ m}$, $\dot{r} = 3\text{ m/s}$, $\ddot{r} = 4\text{ m/s}^2$, $\dot{\theta} = 2\text{ rad/s}$ e $\ddot{\theta} = 1\text{ rad/s}^2$. Determine $a_r$, $a_\theta$ e o módulo da aceleração.

Calcule a componente radial:
$$a_r = \ddot{r} - r\dot{\theta}^2 = 4 - (2)(2)^2 = 4 - 8 = -4\text{ m/s}^2.$$
Calcule a componente transversal:
$$a_\theta = r\ddot{\theta} + 2\dot{r}\dot{\theta} = (2)(1) + 2(3)(2) = 2 + 12 = 14\text{ m/s}^2.$$
Verifique as dimensões: $\ddot{r}$, $r\dot{\theta}^2$, $r\ddot{\theta}$ e $2\dot{r}\dot{\theta}$ têm todos dimensão $[L][T]^{-2} = \text{m/s}^2$. O módulo é $a = \sqrt{(-4)^2 + 14^2} = \sqrt{16 + 196} = \sqrt{212} \approx 14,56\text{ m/s}^2$.

## Casos limites e validade

Quando $r = R$ é constante ($\dot{r} = \ddot{r} = 0$) e $\ddot{z} = 0$, $a_r = -R\dot{\theta}^2$ e $a_\theta = R\ddot{\theta}$, recuperando o movimento circular não uniforme. Quando $\dot{\theta} = \ddot{\theta} = 0$, a fórmula se simplifica para $\mathbf{a} = \ddot{r}\hat{\mathbf{r}} + \ddot{z}\hat{\mathbf{z}}$, movimento retilíneo radial-axial. Assim como na velocidade polar, a base cilíndrica é singular ao longo da reta $r = 0$, onde coordenadas cartesianas devem ser usadas em seu lugar.

### Erro comum

Os estudantes rotineiramente esquecem o fator 2 no termo transversal $2\dot{r}\dot{\theta}$, escrevendo $r\ddot{\theta} + \dot{r}\dot{\theta}$ em vez disso. Uma contribuição $\dot{r}\dot{\theta}$ vem de derivar $r$ dentro de $r\dot{\theta}\hat{\boldsymbol{\theta}}$ e a segunda contribuição idêntica vem de derivar $\hat{\mathbf{r}}$ dentro de $\dot{r}\hat{\mathbf{r}}$. Ambas são obrigatórias.

## Conceitos relacionados

Esta aula se apoia em Velocidade em coordenadas polares e cilíndricas e Regra do produto. Ela dá suporte a Vínculos cinemáticos e graus de liberdade e Referenciais girantes e forças fictícias.
