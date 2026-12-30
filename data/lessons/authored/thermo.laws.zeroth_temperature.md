# Equilíbrio térmico e a lei zero

Dois corpos macroscópicos colocados em contato através de uma parede diatérmica condutora de calor trocam energia até que suas propriedades macroscópicas parem de mudar. Esse estado estacionário é o equilíbrio térmico. A lei zero da termodinâmica eleva essa observação a uma relação de equivalência que define a temperatura empírica como uma única variável de estado escalar. Esse arcabouço governa os estados de equilíbrio de sistemas macroscópicos que contêm partículas suficientes para que as flutuações térmicas sejam desprezíveis.

## Transitividade do equilíbrio térmico

Suponha que o sistema $A$ esteja separado do sistema $B$ por uma parede adiabática que bloqueia a troca de calor, enquanto ambos interagem separadamente, através de paredes diatérmicas, com um terceiro sistema de referência $C$. A lei zero afirma que, se $A$ está em equilíbrio térmico com $C$ e $B$ está em equilíbrio térmico com $C$, então $A$ e $B$ estão em equilíbrio térmico entre si. Reflexividade, simetria e transitividade particionam os estados de equilíbrio em classes de equivalência chamadas isotermas. Qualquer observável físico $X$ de um termômetro $C$ que varie monotonicamente com o estado térmico (como o comprimento da coluna de mercúrio ou a resistência da platina) define uma escala empírica linear
$$\theta(X) = \theta_1 + (\theta_2 - \theta_1)\frac{X - X_1}{X_2 - X_1}.$$

## Escalas Kelvin absoluta e de temperatura empírica

As escalas empíricas dependem da substância termométrica até serem vinculadas a pontos fixos universais e à termodinâmica absoluta. A escala Kelvin fixa o ponto triplo da água em $T_{\text{tr}} = 273.16\text{ K}$ e ancora a escala Celsius por um deslocamento exato:
$$T\text{ (K)} = t\text{ (}^{\circ}\text{C)} + 273.15, \qquad t\text{ (}^{\circ}\text{F)} = \frac{9}{5}t\text{ (}^{\circ}\text{C)} + 32.$$
Crucialmente, uma diferença de temperatura $\Delta T$ em kelvins é igual a $\Delta t$ em graus Celsius, enquanto $\Delta t_{\text{F}} = \frac{9}{5}\Delta T$.

## Termometria a gás a volume constante

Um termômetro a gás a volume constante mede a pressão $P$ a volume $V$ fixo e a compara com a pressão $P_{\text{tr}}$ no ponto triplo da água. À medida que a densidade de preenchimento tende a zero, todos os gases reais fornecem a mesma razão limite:
$$T = 273.16\text{ K} \lim_{P_{\text{tr}} \to 0} \frac{P}{P_{\text{tr}}}.$$
Como esse limite elimina os termos de interação intermolecular, a temperatura do gás ideal coincide com a temperatura termodinâmica absoluta obtida mais adiante a partir de ciclos reversíveis.

## Definição

**Equilíbrio térmico** é o estado macroscópico independente do tempo atingido por sistemas acoplados através de uma parede diatérmica. **Temperatura** $T$ (unidade SI: kelvin, $\text{K}$; dimensão: $\Theta$) é a variável de estado intensiva que assume valores iguais em todos os subsistemas em equilíbrio térmico mútuo. Ao longo da termodinâmica clássica, assumimos estados de equilíbrio local caracterizados por coordenadas intensivas bem definidas, como $T$ e $P$, com a convenção de sinal da energia $\Delta U = Q - W$, em que $W = \int P\,dV$.

## Dedução

Sejam os estados de equilíbrio dos sistemas $A$, $B$ e $C$ rotulados pelas coordenadas mecânicas $(x_A, y_A)$, $(x_B, y_B)$ e $(x_C, y_C)$. O equilíbrio térmico entre $A$ e $C$ impõe uma restrição funcional $f_{AC}(x_A, y_A; x_C, y_C) = 0$, que pode ser resolvida localmente para $y_C = g_{AC}(x_A, y_A; x_C)$. De modo análogo, o equilíbrio entre $B$ e $C$ fornece $y_C = g_{BC}(x_B, y_B; x_C)$. Igualando as duas expressões, obtemos $g_{AC}(x_A, y_A; x_C) = g_{BC}(x_B, y_B; x_C)$. Pela lei zero, o equilíbrio entre $A$ e $B$ não pode depender da variável do termômetro $x_C$. Portanto, $x_C$ deve desaparecer da igualdade, o que implica a existência de funções de estado separadas $\phi_A(x_A, y_A)$ e $\phi_B(x_B, y_B)$ tais que $\phi_A(x_A, y_A) = \phi_B(x_B, y_B) = \theta$. Esse escalar comum $\theta$ é a temperatura empírica.

## Exemplo resolvido

Um termômetro de resistência de platina tem resistência $R_0 = 100.0\ \Omega$ no ponto do gelo ($0^{\circ}\text{C}$) e $R_{100} = 138.5\ \Omega$ no ponto do vapor ($100^{\circ}\text{C}$). Encontre a temperatura empírica Celsius linear e a temperatura Kelvin correspondente quando $R = 115.4\ \Omega$.

Substitua na fórmula de calibração linear de dois pontos:
$$t = 100^{\circ}\text{C} \times \frac{115.4\ \Omega - 100.0\ \Omega}{138.5\ \Omega - 100.0\ \Omega} = 100^{\circ}\text{C} \times \frac{15.4}{38.5} = 40.0^{\circ}\text{C}.$$
Verificação dimensional: $\Omega / \Omega$ é adimensional, restando $^{\circ}\text{C}$. Convertendo para temperatura absoluta, obtemos
$$T = 40.0 + 273.15 = 313.15\text{ K}.$$

## Casos limites e validade

No limite de baixa densidade $P_{\text{tr}} \to 0$, todo termômetro a gás a volume constante converge para a mesma temperatura do gás ideal, independentemente da espécie química. No limite extremo de baixa temperatura $T \to 0\text{ K}$, os termômetros a gás falham porque os gases reais se liquefazem ou se solidificam e a degenerescência quântica se manifesta; termometria magnética ou de ruído deve substituí-los. Em escoamentos fortemente forçados fora do equilíbrio, não existe uma única temperatura escalar, a menos que o equilíbrio térmico local se mantenha nas escalas microscópicas de colisão.

### Erro comum

Os estudantes frequentemente somam 273.15 ao converter uma *variação* de temperatura $\Delta t$ de graus Celsius para kelvins. Como o deslocamento se cancela em qualquer diferença, $\Delta T = (t_2 + 273.15) - (t_1 + 273.15) = t_2 - t_1$. Verifique sempre se uma fórmula exige uma temperatura absoluta $T$ (como em razões) ou um intervalo $\Delta T$.

## Conceitos relacionados

Esta aula se baseia em Conservação da energia mecânica e pontos de retorno. Ela estabelece a base para a Equação de estado do gás ideal.
