# Condição de Armijo para decréscimo suficiente

A condição de Armijo exige um decréscimo suficiente da função objetivo ao longo da direção de busca. Ela descarta passos longos demais para ajudar e curtos demais para gerar progresso.

## Enunciado

\(f(x+\alpha p)\le f(x)+c\alpha\nabla f(x)^{T}p\) com uma constante pequena \(c\), tipicamente \(10^{-4}\). O lado direito é uma reta com leve inclinação negativa.

## Retrocesso

Partindo de \(\alpha=1\), o passo é multiplicado por um fator \(\rho\in(0,1)\) até que a condição seja satisfeita. Cada tentativa custa uma avaliação da função.

## Por que é suficiente

Junto com uma condição de curvatura no mesmo passo, Armijo garante a convergência do método de busca linear. Sozinha, ainda impede crescimento ilimitado.

Para verificar seu entendimento, escreva a desigualdade, comece em um e combine com a curvatura.

Armijo pede uma fração do decréscimo que o gradiente prevê.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, refaça-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
