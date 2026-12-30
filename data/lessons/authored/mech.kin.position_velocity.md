# Posição, deslocamento e velocidade na mecânica

Acompanhar como um objeto se move pelo espaço começa por fixar uma origem de coordenadas e medir onde o objeto se encontra em cada instante de tempo. A posição localiza uma partícula em relação a esse ponto de referência escolhido, o deslocamento captura a variação retilínea orientada entre duas posições e a velocidade quantifica quão rapidamente a posição muda em módulo e direção. Essas grandezas cinemáticas descrevem o movimento puramente de forma geométrica, sem ainda invocar forças ou massa, e permanecem exatas em toda a mecânica clássica desde que o objeto seja bem aproximado por uma partícula pontual movendo-se muito abaixo da velocidade da luz.

## Definição

Seja $\mathbf{r}(t) = x(t)\hat{\mathbf{i}} + y(t)\hat{\mathbf{j}} + z(t)\hat{\mathbf{k}}$ o vetor posição de uma partícula no instante $t$ em um referencial cartesiano inercial fixo com origem $O$. A posição tem dimensão $[L]$ e unidade SI metro ($\text{m}$), enquanto o tempo $t$ tem dimensão $[T]$ e unidade SI segundo ($\text{s}$). Em um intervalo $[t_1, t_2]$ com $\Delta t = t_2 - t_1 > 0$, o vetor deslocamento é $\Delta \mathbf{r} = \mathbf{r}(t_2) - \mathbf{r}(t_1)$ em metros. A velocidade média é $\mathbf{v}_{\text{méd}} = \Delta \mathbf{r} / \Delta t$ e a velocidade instantânea é a derivada temporal $\mathbf{v}(t) = d\mathbf{r}/dt$, ambas com dimensão $[L][T]^{-1}$ e unidade SI $\text{m/s}$. Ao longo de um único eixo, o sentido positivo de $x$ aponta na direção de referência escolhida, de modo que $v_x$ negativo indica movimento no sentido de $x$ decrescente.

## Vetores posição e deslocamento ao longo da trajetória

Uma partícula pode percorrer uma longa trajetória curva e ainda assim terminar com deslocamento pequeno ou nulo, porque o deslocamento depende apenas das coordenadas inicial e final. A distância percorrida é um escalar não negativo igual ao comprimento de arco $\int_{t_1}^{t_2} \|\mathbf{v}(t)\|\,dt$, enquanto o deslocamento $\Delta\mathbf{r}$ é um vetor que pode se anular sempre que a partícula retorna à sua posição inicial. Deslocar a origem das coordenadas por um vetor constante $\mathbf{r}_0$ transforma $\mathbf{r}(t)$ em $\mathbf{r}(t) - \mathbf{r}_0$, deixando todo deslocamento $\Delta\mathbf{r}$ estritamente invariante.

## Velocidade média e instantânea

A velocidade média fornece a velocidade constante que produziria o mesmo deslocamento líquido ao longo de $\Delta t$. Reduzir $\Delta t$ tendendo a zero concentra-se no movimento imediato da partícula no instante $t$, produzindo o vetor tangente $\mathbf{v}(t) = \dot{x}\hat{\mathbf{i}} + \dot{y}\hat{\mathbf{j}} + \dot{z}\hat{\mathbf{k}}$. A rapidez é o módulo escalar $v(t) = \|\mathbf{v}(t)\| = \sqrt{v_x^2 + v_y^2 + v_z^2} \ge 0$. A rapidez média é igual à distância total dividida por $\Delta t$, que excede $\|\mathbf{v}_{\text{méd}}\|$ sempre que a direção da velocidade muda durante o intervalo.

## Integrando a velocidade para recuperar o deslocamento

Como a velocidade é a derivada temporal da posição, o teorema fundamental do cálculo reconstrói o deslocamento líquido a partir de um histórico de velocidade conhecido:
$$\mathbf{r}(t_2) - \mathbf{r}(t_1) = \int_{t_1}^{t_2} \mathbf{v}(t)\,dt.$$
Em uma dimensão, a área orientada entre a curva $v_x(t)$ e o eixo do tempo é igual a $\Delta x$, com regiões abaixo do eixo contribuindo com deslocamento negativo.

## Dedução

Considere uma partícula na posição $\mathbf{r}(t)$ no instante $t$ e em $\mathbf{r}(t + \Delta t)$ um breve intervalo $\Delta t$ depois. Formar o quociente de diferenças $\Delta\mathbf{r}/\Delta t$ produz um vetor paralelo à corda secante que liga os dois pontos da trajetória. Expandir cada componente cartesiana em série de Taylor fornece $x(t + \Delta t) = x(t) + \dot{x}(t)\Delta t + O(\Delta t^2)$, e analogamente para $y$ e $z$. Subtrair $\mathbf{r}(t)$, dividir por $\Delta t$ e tomar $\Delta t \to 0$ elimina todos os termos de ordem superior e deixa $\mathbf{v}(t) = \dot{x}\hat{\mathbf{i}} + \dot{y}\hat{\mathbf{j}} + \dot{z}\hat{\mathbf{k}}$, que é tangente à trajetória em $\mathbf{r}(t)$.

## Exemplo resolvido

Um carrinho robótico se move ao longo de um trilho horizontal retilíneo ($x$ positivo para a direita) com posição $x(t) = 3t^2 - 4t + 5$, em que $x$ está em metros e $t$ em segundos. Determine o deslocamento do carrinho de $t_1 = 1\text{ s}$ a $t_2 = 4\text{ s}$, sua velocidade média nesse intervalo e sua velocidade instantânea em $t = 4\text{ s}$.

Calcule os extremos: $x(1) = 3(1)^2 - 4(1) + 5 = 4\text{ m}$ e $x(4) = 3(4)^2 - 4(4) + 5 = 48 - 16 + 5 = 37\text{ m}$. O deslocamento é $\Delta x = 37 - 4 = 33\text{ m}$. Em $\Delta t = 4 - 1 = 3\text{ s}$, a velocidade média é $v_{\text{méd}} = 33\text{ m} / 3\text{ s} = 11\text{ m/s}$. Derivando termo a termo, obtém-se $v_x(t) = dx/dt = 6t - 4$, em que o coeficiente 6 tem unidades $\text{m/s}^2$ e $-4$ tem unidades $\text{m/s}$. Em $t = 4\text{ s}$, $v_x(4) = 6(4) - 4 = 20\text{ m/s}$. Verificação dimensional: $(\text{m/s}^2)(\text{s}) = \text{m/s}$.

## Casos limites e validade

Quando a velocidade é constante ($\mathbf{v}(t) = \mathbf{v}_0$), a integral se reduz a $\Delta\mathbf{r} = \mathbf{v}_0\Delta t$ e a velocidade instantânea é igual à velocidade média em todo intervalo. À medida que $\Delta t \to 0$ em qualquer trajetória suave, a corda secante se aproxima da tangente e $\mathbf{v}_{\text{méd}} \to \mathbf{v}(t)$. A descrição por partícula pontual deixa de valer se o tamanho finito ou a rotação do corpo afetar a posição medida, e a hipótese de trajetória clássica deixa de valer em escalas atômicas, em que a incerteza quântica impede atribuir simultaneamente posição e momento exatos.

### Erro comum

Estudantes frequentemente igualam a rapidez média ao módulo da velocidade média. Em um percurso de ida e volta de $100\text{ m}$ na ida e $100\text{ m}$ na volta em $20\text{ s}$, a velocidade média é $0\text{ m/s}$ porque $\Delta x = 0$, enquanto a rapidez média é $200 / 20 = 10\text{ m/s}$. Sempre verifique se a direção se inverte antes de calcular uma média.

## Conceitos relacionados

Esta aula se apoia em Derivada como coeficiente angular da reta tangente e Vetores: módulo e direção. Ela dá suporte a Aceleração e cinemática com aceleração constante, Movimento circular uniforme e não uniforme, Velocidade relativa e referenciais de Galileu e Descrições de escoamento lagrangiana e euleriana.
