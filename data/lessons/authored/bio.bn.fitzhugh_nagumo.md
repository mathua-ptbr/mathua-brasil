# Excitabilidade no plano de fase de FitzHugh-Nagumo

O modelo de FitzHugh-Nagumo reduz a dinâmica de Hodgkin-Huxley a duas variáveis: uma variável rápida do tipo voltagem, com uma nulclina cúbica, e uma variável lenta de recuperação, com uma nulclina linear. Apesar de sua simplicidade, ele captura a excitabilidade, o limiar, a forma do potencial de ação e a recuperação refratária. A geometria do plano de fase mostra por que uma entrada pequena pode decair enquanto uma entrada maior dispara uma grande excursão.

## Hipóteses do modelo

As equações de FitzHugh-Nagumo são $\frac{dv}{dt}=v-\frac{v^3}{3}-w+I$ e $\frac{dw}{dt}=\varepsilon(v+a-bw)$. Aqui $v$ é a variável rápida de excitação, $w$ é a variável lenta de recuperação, $I$ é a corrente aplicada e $a,b,\varepsilon>0$ são parâmetros com $0<\varepsilon\ll 1$, o que dá a separação de escalas de tempo. O termo cúbico produz a nulclina rápida em forma de N, $w=v-v^3/3+I$. A nulclina lenta é a reta $w=(v+a)/b$. O modelo é um sistema autônomo planar com parâmetros constantes e sem ruído ou acoplamento espacial.

## Dedução

### Equações de FitzHugh-Nagumo e nulclinas

O campo vetorial é $\dot v=v-v^3/3-w+I$ e $\dot w=\varepsilon(v+a-bw)$. As nulclinas são obtidas igualando as derivadas a zero. A nulclina de $v$ é $w=v-v^3/3+I$, uma cúbica decrescente e depois crescente, com extremos locais onde $1-v^2=0$, isto é, $v=\pm 1$. Entre $v=-1$ e $v=1$ a inclinação $1-v^2$ é positiva; fora desse intervalo é negativa. A nulclina de $w$ é $w=(v+a)/b$, uma reta de inclinação $1/b>0$. Os equilíbrios são as interseções da cúbica com a reta. A nulclina cúbica é chamada de forma de N porque seu ramo do meio tem inclinação positiva e atua como região de limiar. Nos ramos esquerdo e direito da cúbica, a deriva lenta é governada por $\dot w$, enquanto os saltos rápidos ocorrem quase horizontalmente ao longo de $\dot v=0$, pois $|\dot v|$ é muito mais rápido que $|\dot w|$ quando $\varepsilon$ é pequeno.

## Excitabilidade e geometria do plano de fase

Suponha que o equilíbrio esteja no ramo esquerdo da nulclina de $v$, perto de $v< -1$. Uma perturbação pequena que não leve o estado além do ramo do meio relaxa de volta ao equilíbrio, pois $\dot v$ e $\dot w$ o restauram. Se a perturbação empurrar $v$ além do máximo local próximo de $v=1$, o estado cai no fluxo rápido em direção ao ramo direito da cúbica. Ali $\dot w>0$ eleva $w$ lentamente, deslizando o estado para cima até atingir o joelho próximo de $v=1$ ou o ramo superior direito, e então salta de volta ao ramo esquerdo. O salto para a direita, seguido da recuperação lenta e do salto para a esquerda, forma uma excursão semelhante a um potencial de ação. Se os parâmetros colocarem o equilíbrio no ramo do meio com inclinação positiva, o equilíbrio é instável e o sistema pode se estabilizar em um ciclo limite em vez de um único pulso.

## Estabilidade linear no equilíbrio

O jacobiano em um ponto $(v,w)$ é $J=\begin{pmatrix}1-v^2&-1\\\varepsilon&-\varepsilon b\end{pmatrix}$, pois $\partial \dot v/\partial v=1-v^2$, $\partial \dot v/\partial w=-1$, $\partial \dot w/\partial v=\varepsilon$ e $\partial \dot w/\partial w=-\varepsilon b$. Seu traço é $T=1-v^2-\varepsilon b$ e o determinante é $D=(1-v^2)(-\varepsilon b)+\varepsilon=\varepsilon(1-b+bv^2)$. Um equilíbrio no ramo do meio, onde $1-v^2>0$, pode ter traço positivo se $1-v^2>\varepsilon b$, tornando-o instável; nos ramos externos $1-v^2<0$, o traço é negativo para $b>0$ e o equilíbrio é estável quando $D>0$. Bifurcações de Hopf ocorrem onde $T=0$ e $D>0$, permitindo a transição de um estado de repouso estável para disparos repetitivos.

## Exemplo resolvido

Tome $v=0$, $I=0$ e parâmetros $a=0.7$, $b=0.8$, $\varepsilon=0.08$. O valor da nulclina de $v$ em $v=0$ é $w=0-0+0=0$. A nulclina de $w$ dá $w=(0+0.7)/0.8=0.875$, então as retas não se intersectam em $v=0$; é preciso resolver $v-v^3/3+I=(v+a)/b$ para encontrar o equilíbrio. Em $v=0.5$, a nulclina de $v$ é $w=0.5-0.125/3=0.5-0.0417=0.4583$, enquanto a nulclina de $w$ é $w=(0.5+0.7)/0.8=1.5$, então o campo vetorial aponta para $w$ menor. Para o traço do jacobiano em $v=0.5$, $T=1-0.25-0.08\cdot 0.8=0.75-0.064=0.686$, positivo; assim, um equilíbrio com $v=0.5$ seria instável se o determinante fosse positivo.

## Contraexemplo e limitações

O modelo de FitzHugh-Nagumo é uma redução qualitativa e não reproduz todas as correntes detalhadas de Hodgkin-Huxley nem a forma exata de um potencial de ação real. Ele tem apenas duas variáveis, então não pode representar com fidelidade total as escalas de tempo separadas de ativação e inativação do sódio. As escolhas de parâmetros variam entre livros-texto e algumas convenções de sinal usam $-v^3/3$ com nomes de parâmetros diferentes; aplicar as fórmulas de traço e determinante exige compatibilizar a convenção de sinal das equações. Para $\varepsilon$ não pequeno, o argumento de separação de escalas de tempo enfraquece e a geometria dos saltos no plano de fase é aproximada. Por fim, o modelo planar determinístico não pode gerar caos, ao contrário de modelos de neurônio de dimensão mais alta.

### Erro comum

Os estudantes frequentemente confundem a nulclina de $v$ com a trajetória da solução. As nulclinas são lugares geométricos onde uma das derivadas se anula; as trajetórias as cruzam vertical ou horizontalmente, dependendo de qual derivada é nula. Outro erro é calcular a estabilidade usando $v$ como coordenada, mas esquecer o termo $-\varepsilon b$ no traço. Por fim, podem pensar que qualquer condição inicial produz um potencial de ação; estados iniciais abaixo do limiar retornam ao equilíbrio de repouso estável.

## Conceitos relacionados

Esta aula se apoia na excitabilidade de Hodgkin-Huxley e na análise planar do plano de fase. Ela conduz aos modelos de integração e disparo, às oscilações de relaxação e à excitabilidade em meios excitáveis.
