# Diagramas de teia e estabilidade pelo multiplicador para mapas

Um diagrama de teia visualiza iterações de um mapa unidimensional alternando passos verticais até o gráfico e passos horizontais até a diagonal. Perto de um ponto fixo, a geometria da teia é controlada pela inclinação do mapa, chamada de multiplicador. Esta aula conecta a escada ou espiral visual à condição analítica de estabilidade $|F'(N^*)|<1$ e mostra como os desvios decaem ou crescem.

## Hipóteses do modelo

Considere um mapa suave $x_{t+1}=F(x_t)$ em um intervalo com um ponto fixo $x^*=F(x^*)$. Perto de $x^*$, seja $\mu=F'(x^*)$ o multiplicador. A aproximação linear é $x_t-x^*\approx \mu^t(x_0-x^*)$. As teias usam o gráfico $y=F(x)$ e a diagonal $y=x$; um ponto fixo é uma interseção dos dois. A análise é local, salvo indicação em contrário, e supõe que $F$ é diferenciável perto de $x^*$.

## Construção da teia e passo pela diagonal

Partindo de $x_0$ no eixo horizontal, mova verticalmente até $(x_0,F(x_0))$ e, em seguida, horizontalmente até a diagonal em $(F(x_0),F(x_0))$. Repetindo, obtém-se uma escada ou espiral cujas coordenadas horizontais sucessivas são $x_1=F(x_0)$, $x_2=F(x_1)$ e assim por diante. A distância vertical com sinal até a diagonal é $F(x_t)-x_t$. Se essa distância for positiva, a órbita se move para a direita; se negativa, move-se para a esquerda. A diagonal não é uma aproximação; é o dispositivo exato que leva a saída $F(x_t)$ de volta à próxima entrada. Um ponto fixo aparece onde quer que o gráfico cruze a diagonal, e a inclinação do gráfico nesse ponto determina se a teia é atraída ou repelida pelo cruzamento.

## Dedução

### Critério do multiplicador para estabilidade local

Seja $x_t=x^*+\epsilon_t$ com $|\epsilon_0|$ pequeno. A expansão de Taylor dá $\epsilon_{t+1}=F(x^*+\epsilon_t)-F(x^*)\approx \mu\epsilon_t+O(\epsilon_t^2)$ onde $\mu=F'(x^*)$. Iterando, obtém-se $\epsilon_t\approx \mu^t\epsilon_0$. Portanto, $|\epsilon_t|\to 0$ se $|\mu|<1$, e o ponto fixo é localmente assintoticamente estável. Se $|\mu|>1$, o desvio cresce exponencialmente e o ponto fixo é instável. Se $|\mu|=1$, a linearização é inconclusiva e os termos não lineares decidem. Para o mapa logístico $F(x)=rx(1-x)$, o ponto fixo não nulo tem $\mu=2-r$, de modo que a teia espirala para dentro para $1<r<3$, torna-se neutra em $r=3$ e espirala para fora para $r>3$. Em uma contração linear com multiplicador $a\in(0,1)$, o desvio após $n$ passos é $a^n$ do desvio inicial.

## Convergência e órbitas não convergentes

Para uma contração com $0<a<1$, a teia se aproxima do ponto fixo monotonicamente por um lado. Para um multiplicador negativo com $-1<\mu<0$, a órbita alterna de lado e espirala para dentro. Quando $|\mu|>1$, a órbita se afasta e um mapa não linear pode se acomodar em um ciclo ou em um atrator caótico em vez do ponto fixo. O fator de convergência após $n$ passos é $|\mu|^n$, de modo que a meia-vida de um desvio é $\ln(1/2)/\ln|\mu|$ quando $0<|\mu|<1$. Um diagnóstico útil é traçar $|F(x_t)-x_t|$ em função de $t$: decaimento geométrico indica estabilidade linear, enquanto oscilações não monotônicas ou sustentadas indicam um ciclo ou comportamento não linear.

## Exemplo resolvido

Tome o mapa logístico com $r=2.5$. O ponto fixo não nulo é $x^*=1-1/2.5=0.6$ e o multiplicador é $\mu=2-2.5=-0.5$. Partindo de $x_0=0.4$, o primeiro passo dá $x_1=2.5(0.4)(0.6)=0.6$, já no ponto fixo. Partindo de $x_0=0.2$, $x_1=2.5(0.2)(0.8)=0.4$ e $x_2=2.5(0.4)(0.6)=0.6$. O desvio em relação a 0.6 passou de $-0.4$ para $-0.2$, um fator de 0.5 por passo, compatível com $|\mu|=0.5$. Para um mapa linear com multiplicador 0.8, após 10 passos resta apenas $0.8^{10}\approx 0.1074$ do desvio inicial.

## Contraexemplo e limitações

Um erro comum é calcular o multiplicador na origem em vez de no ponto fixo não nulo. Para o mapa logístico em $x=0$, o multiplicador é $r$, de modo que $x=0$ é instável para $r>1$, ainda que uma teia iniciada perto de zero possa inicialmente se mover para a direita. Outro erro é chamar de divergente uma teia que espirala para fora quando ela pode se acomodar em um dois-ciclo estável. Por fim, quando $|\mu|=1$, não se pode concluir a estabilidade apenas pela inclinação: o mapa $F(x)=x-x^3$ tem multiplicador um em zero, mas é localmente atrator, enquanto $F(x)=x+x^3$ tem multiplicador um e é repulsor.

### Erro comum

Os estudantes frequentemente pensam que um multiplicador negativo significa instabilidade. Um multiplicador de $-0.5$ tem módulo menor que um e produz alternância amortecida, que é estável. Eles também confundem a distância vertical da curva até a diagonal com o erro em relação ao ponto fixo; a distância até a diagonal é $F(x)-x$, que se anula em todo ponto fixo, mas seu sinal sozinho não fornece o multiplicador.

## Conceitos relacionados

Esta aula se apoia em mapas discretos e derivadas. Ela se conecta à estabilidade de pontos fixos, à duplicação de período e ao mapa logístico.
