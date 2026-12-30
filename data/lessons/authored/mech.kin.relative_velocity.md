# Velocidade relativa galileana e referenciais

O movimento não tem um pano de fundo absoluto na mecânica newtoniana: um passageiro caminhando pelo corredor de um trem se move lentamente em relação aos assentos, rapidamente em relação à plataforma da estação e em um ângulo oblíquo em relação a um carro que passa. A relatividade galileana fornece a transformação clássica exata que conecta medidas de posição, velocidade e aceleração feitas por observadores que se movem com velocidade constante uns em relação aos outros. Essas regras vetoriais lineares valem com alta precisão sempre que todas as velocidades forem muito menores que a velocidade da luz $c \approx 3 \times 10^8\text{ m/s}$.

## Definição

Sejam $S$ e $S'$ dois referenciais inerciais cujos eixos coordenados permanecem paralelos e cujas origens coincidem em $t = 0$. Suponha que o referencial $S'$ se move com velocidade constante $\mathbf{V}$ ($\text{m/s}$, dimensão $[L][T]^{-1}$) em relação ao referencial $S$. Uma partícula localizada em $\mathbf{r}(t)$ em $S$ tem posição $\mathbf{r}'(t)$ em $S'$ no mesmo tempo universal $t' = t$ ($\text{s}$). Escrevemos $\mathbf{v}_{A/B}$ para a velocidade do objeto $A$ medida no referencial de repouso do objeto $B$, satisfazendo a regra de antissimetria $\mathbf{v}_{B/A} = -\mathbf{v}_{A/B}$.

## Transformações galileanas de coordenadas e velocidade

Sob a transformação galileana,
$$\mathbf{r}'(t) = \mathbf{r}(t) - \mathbf{V}t, \qquad t' = t.$$
Derivando em relação ao tempo, obtém-se a regra de adição de velocidades:
$$\mathbf{v}' = \mathbf{v} - \mathbf{V} \iff \mathbf{v} = \mathbf{v}' + \mathbf{V}.$$
Equivalentemente, na notação com índices para três objetos $A$, $B$ e $C$, a regra da cadeia para a velocidade relativa é $\mathbf{v}_{A/C} = \mathbf{v}_{A/B} + \mathbf{v}_{B/C}$.

## Travessias bidimensionais e navegação vetorial

Quando um barco atravessa um rio ou uma aeronave voa através de um vento cruzado, a velocidade em relação ao solo é a soma vetorial da velocidade da embarcação em relação ao meio e da velocidade do meio em relação ao solo:
$$\mathbf{v}_{\text{embarcação/solo}} = \mathbf{v}_{\text{embarcação/meio}} + \mathbf{v}_{\text{meio/solo}}.$$
Para atravessar em linha reta um rio de largura $W$ com correnteza de velocidade $u$ usando um barco com velocidade na água $v_b > u$, o barco deve apontar rio acima em um ângulo $\sin\phi = u / v_b$, resultando em velocidade de travessia $\sqrt{v_b^2 - u^2}$.

## Invariância da aceleração entre referenciais inerciais

Derivando $\mathbf{v}' = \mathbf{v} - \mathbf{V}$ mais uma vez, enquanto $\mathbf{V}$ é constante, obtém-se
$$\mathbf{a}' = \frac{d\mathbf{v}'}{dt} = \frac{d\mathbf{v}}{dt} - \mathbf{0} = \mathbf{a}.$$
Como todo observador inercial mede exatamente a mesma aceleração $\mathbf{a}$ e a mesma massa $m$, a segunda lei de Newton $\mathbf{F} = m\mathbf{a}$ assume a forma idêntica em todos os referenciais inerciais.

## Dedução

No instante $t$, a origem $O'$ do referencial $S'$ está em $\mathbf{R}_{O'/O}(t) = \mathbf{V}t$ em relação à origem $O$ do referencial $S$. Pela adição vetorial das setas de posição, $\mathbf{r}(t) = \mathbf{R}_{O'/O}(t) + \mathbf{r}'(t) = \mathbf{V}t + \mathbf{r}'(t)$. Tomando a derivada em relação ao tempo sob a hipótese newtoniana $t' = t$, obtém-se $\dot{\mathbf{r}} = \mathbf{V} + \dot{\mathbf{r}}'$. Uma segunda derivada em relação ao tempo com $\dot{\mathbf{V}} = \mathbf{0}$ produz $\ddot{\mathbf{r}} = \ddot{\mathbf{r}}'$, provando a invariância galileana da aceleração.

## Exemplo resolvido

Uma balsa capaz de $v_b = 10\text{ m/s}$ em água parada deve atravessar um rio de largura $W = 240\text{ m}$ que flui para o leste a $u = 6\text{ m/s}$, de modo que sua trajetória resultante vá em linha reta para o norte até o cais oposto. Encontre a velocidade resultante em relação ao solo na direção norte e o tempo de travessia.

Seja $+x$ apontando para o leste e $+y$ apontando para o norte. Para cancelar a correnteza para o leste, define-se a componente $x$ da velocidade da balsa em relação à água como $v_{bx} = -6\text{ m/s}$. Como $v_{bx}^2 + v_{by}^2 = v_b^2$, a componente para o norte é
$$v_{by} = \sqrt{v_b^2 - u^2} = \sqrt{10^2 - 6^2} = \sqrt{100 - 36} = \sqrt{64} = 8\text{ m/s}.$$
A velocidade em relação ao solo é $\mathbf{v}_{\text{balsa/solo}} = (-6 + 6)\hat{\mathbf{i}} + 8\hat{\mathbf{j}} = 8\hat{\mathbf{j}}\text{ m/s}$. Atravessar $W = 240\text{ m}$ leva $t = W / v_{by} = 240\text{ m} / (8\text{ m/s}) = 30\text{ s}$. Verificação dimensional: $\text{m}/(\text{m/s}) = \text{s}$.

## Casos limites e validade

Quando $\mathbf{V} = \mathbf{0}$, os referenciais $S$ e $S'$ coincidem ($\mathbf{v}' = \mathbf{v}$). No problema do rio, se $u \to v_b^-$, a velocidade para o norte $\sqrt{v_b^2 - u^2} \to 0$ e o tempo de travessia diverge; para $u \ge v_b$ nenhuma travessia em linha reta para o norte é possível. A adição galileana falha em velocidades relativísticas, onde $v/c$ não é desprezível, porque a fórmula de adição de velocidades de Einstein limita todas as velocidades a $c$ e substitui o tempo universal $t' = t$ pela transformação de Lorentz.

### Erro comum

Os estudantes frequentemente invertem o sinal em $\mathbf{v}_{A/B} = \mathbf{v}_A - \mathbf{v}_B$, calculando $\mathbf{v}_B - \mathbf{v}_A$ em vez disso. Lembre-se de que, se você está no carro $B$ movendo-se a $+20\text{ m/s}$ e ultrapassa o carro $A$ movendo-se a $+15\text{ m/s}$, o carro $A$ parece se mover para trás em relação a você: $v_{A/B} = 15 - 20 = -5\text{ m/s}$.

## Conceitos relacionados

Esta aula se baseia em Posição, deslocamento e velocidade na mecânica e em Adição vetorial e multiplicação por escalar. Ela estabelece a base para Inércia e a primeira lei de Newton e para Relatividade especial e transformações de Lorentz.
