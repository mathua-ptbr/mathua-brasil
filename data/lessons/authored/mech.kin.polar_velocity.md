# Velocidade em coordenadas polares e cilíndricas

Muitos sistemas físicos — um planeta orbitando uma estrela, uma conta deslizando ao longo de um arame em rotação ou um fluido girando dentro de um tubo — exibem simetria natural em torno de um eixo ou de um ponto central. Descrever tais movimentos em coordenadas cartesianas mistura a expansão radial com a rotação angular em expressões acopladas e emaranhadas. As coordenadas polares $(r, \theta)$ no plano e as coordenadas cilíndricas $(r, \theta, z)$ em três dimensões alinham os vetores de base diretamente com as direções radial, azimutal e axial locais, separando de forma limpa o movimento de estiramento do movimento de rotação.

## Definição

Em coordenadas cilíndricas, um ponto é localizado pela distância radial $r \ge 0$ ($\text{m}$, dimensão $[L]$) a partir do eixo $z$, pelo ângulo azimutal $\theta$ (adimensional, radianos) medido no sentido anti-horário a partir do eixo $+x$ e pela altura axial $z$ ($\text{m}$). A tríade ortonormal dextrógira local é
$$\hat{\mathbf{r}} = \cos\theta\,\hat{\mathbf{i}} + \sin\theta\,\hat{\mathbf{j}}, \qquad \hat{\boldsymbol{\theta}} = -\sin\theta\,\hat{\mathbf{i}} + \cos\theta\,\hat{\mathbf{j}}, \qquad \hat{\mathbf{z}} = \hat{\mathbf{k}}.$$
Diferentemente dos vetores unitários cartesianos, $\hat{\mathbf{r}}$ e $\hat{\boldsymbol{\theta}}$ giram conforme o azimute $\theta(t)$ da partícula varia. O vetor posição é $\mathbf{r} = r\hat{\mathbf{r}} + z\hat{\mathbf{z}}$ e o vetor velocidade $\mathbf{v} = v_r\hat{\mathbf{r}} + v_\theta\hat{\boldsymbol{\theta}} + v_z\hat{\mathbf{z}}$ tem unidades SI $\text{m/s}$ e dimensão $[L][T]^{-1}$.

## Vetores de base polar em rotação

Como $\hat{\mathbf{r}}$ e $\hat{\boldsymbol{\theta}}$ dependem de $\theta(t)$, suas derivadas temporais são não nulas sempre que $\dot{\theta} \neq 0$:
$$\frac{d\hat{\mathbf{r}}}{dt} = \dot{\theta}\hat{\boldsymbol{\theta}}, \qquad \frac{d\hat{\boldsymbol{\theta}}}{dt} = -\dot{\theta}\hat{\mathbf{r}}, \qquad \frac{d\hat{\mathbf{z}}}{dt} = \mathbf{0}.$$
Derivar um vetor unitário sempre produz um vetor perpendicular a ele mesmo, pois $\hat{\mathbf{u}}\cdot\hat{\mathbf{u}} = 1$ implica $\hat{\mathbf{u}}\cdot\dot{\hat{\mathbf{u}}} = 0$.

## Componentes radial, transversal e axial da velocidade

Derivar $\mathbf{r} = r\hat{\mathbf{r}} + z\hat{\mathbf{z}}$ fornece a velocidade em coordenadas cilíndricas:
$$\mathbf{v} = \dot{r}\hat{\mathbf{r}} + r\dot{\theta}\hat{\boldsymbol{\theta}} + \dot{z}\hat{\mathbf{z}}.$$
Assim, $v_r = \dot{r}$ mede a taxa de movimento radial para fora, $v_\theta = r\dot{\theta}$ mede a velocidade de giro transversal perpendicular ao vetor raio e $v_z = \dot{z}$ mede o movimento vertical ao longo do eixo de simetria.

## Módulo da velocidade e conversão para componentes cartesianas

Como $\{\hat{\mathbf{r}}, \hat{\boldsymbol{\theta}}, \hat{\mathbf{z}}\}$ é ortonormal em todos os pontos, o quadrado do módulo da velocidade é simplesmente a soma dos quadrados das componentes:
$$v^2 = \dot{r}^2 + (r\dot{\theta})^2 + \dot{z}^2.$$
As componentes cartesianas da velocidade seguem-se projetando sobre $\hat{\mathbf{i}}$ e $\hat{\mathbf{j}}$: $v_x = \dot{r}\cos\theta - r\dot{\theta}\sin\theta$ e $v_y = \dot{r}\sin\theta + r\dot{\theta}\cos\theta$.

## Dedução

Expresse o vetor posição no plano como $\mathbf{r}(t) = r(t)\hat{\mathbf{r}}(\theta(t))$ com $\hat{\mathbf{r}} = \cos\theta\,\hat{\mathbf{i}} + \sin\theta\,\hat{\mathbf{j}}$. Aplicando a regra do produto, obtém-se
$$\mathbf{v} = \frac{d}{dt}(r\hat{\mathbf{r}}) = \dot{r}\hat{\mathbf{r}} + r\frac{d\hat{\mathbf{r}}}{dt}.$$
Derivando $\hat{\mathbf{r}}$ pela regra da cadeia, obtém-se
$$\frac{d\hat{\mathbf{r}}}{dt} = (-\sin\theta\,\hat{\mathbf{i}} + \cos\theta\,\hat{\mathbf{j}})\dot{\theta} = \dot{\theta}\hat{\boldsymbol{\theta}}.$$
Substituindo de volta e adicionando o termo axial fixo $\frac{d}{dt}(z\hat{\mathbf{z}}) = \dot{z}\hat{\mathbf{z}}$, obtém-se $\mathbf{v} = \dot{r}\hat{\mathbf{r}} + r\dot{\theta}\hat{\boldsymbol{\theta}} + \dot{z}\hat{\mathbf{z}}$.

## Exemplo resolvido

Uma conta desliza para fora ao longo de uma haste horizontal em rotação enquanto a haste gira com velocidade angular constante $\dot{\theta} = 4\text{ rad/s}$. No instante em que $r = 3\text{ m}$, a conta desliza radialmente para fora a $\dot{r} = 5\text{ m/s}$ e não sobe nenhum eixo vertical ($\dot{z} = 0$). Calcule a velocidade radial, a velocidade transversal e o módulo da velocidade total da conta.

A componente radial é $v_r = \dot{r} = 5\text{ m/s}$. A componente transversal é $v_\theta = r\dot{\theta} = (3\text{ m})(4\text{ rad/s}) = 12\text{ m/s}$. Como $\hat{\mathbf{r}}$ e $\hat{\boldsymbol{\theta}}$ são ortogonais, o módulo da velocidade total é
$$v = \sqrt{v_r^2 + v_\theta^2} = \sqrt{5^2 + 12^2} = \sqrt{25 + 144} = \sqrt{169} = 13\text{ m/s}.$$
Verificação dimensional: $r\dot{\theta}$ tem dimensão $[L][T]^{-1} = \text{m/s}$, compatível com $\dot{r}$.

## Casos limites e validade

Quando $r = R$ é constante ($\dot{r} = 0$) e $\dot{z} = 0$, a expressão se reduz a $\mathbf{v} = R\dot{\theta}\hat{\boldsymbol{\theta}}$, recuperando o movimento circular. Quando $\dot{\theta} = 0$ e $\dot{z} = 0$, a partícula se move puramente na direção radial ao longo de um raio fixo com $\mathbf{v} = \dot{r}\hat{\mathbf{r}}$. Na singularidade de coordenadas $r = 0$, o azimute $\theta$ e os vetores unitários $\hat{\mathbf{r}}, \hat{\boldsymbol{\theta}}$ são indefinidos, de modo que trajetórias que passam diretamente pela origem são melhor analisadas em coordenadas cartesianas nas proximidades de $r = 0$.

### Erro comum

Um erro frequente é escrever $\mathbf{v} = \dot{r}\hat{\mathbf{r}} + \dot{\theta}\hat{\boldsymbol{\theta}}$, omitindo o fator $r$ na componente transversal. Verifique as dimensões imediatamente: $\dot{\theta}$ tem unidades $\text{s}^{-1}$, não $\text{m/s}$, portanto nunca pode ser uma velocidade linear sem ser multiplicado pela distância radial $r$.

## Conceitos relacionados

Esta aula se baseia em Movimento circular uniforme e não uniforme e em A inclinação de uma curva polar. Ela prepara diretamente para Aceleração em coordenadas polares e cilíndricas.
