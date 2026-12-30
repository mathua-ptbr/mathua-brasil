# Convergência de métodos de ponto interior

Os métodos de ponto interior convergem em um número de iterações que cresce com o logaritmo da precisão, e não com o tamanho do problema.

## O número de iterações

Cada passo reduz a lacuna de complementaridade por um fator constante. Atingir uma lacuna a partir de uma lacuna inicial exige aproximadamente o logaritmo da razão dividido pelo logaritmo da redução.

## Trabalho por iteração

Uma fatoração da matriz KKT domina o custo. Seu tamanho cresce com as variáveis e as restrições, de modo que o trabalho total é o número de iterações vezes a fatoração.

## Cotas polinomiais

As cotas de pior caso são polinomiais na dimensão e no número de bits dos dados. O fator logarítmico na precisão é o que torna os métodos competitivos.

Para verificar sua compreensão, aplique um fator de redução, estime uma fatoração e leia uma cota de pior caso.

A complexidade do ponto interior é logarítmica na precisão e polinomial no tamanho.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, e não uma aproximação.
