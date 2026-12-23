# Gradientes conjugados

O método dos gradientes conjugados resolve um sistema simétrico positivo definido minimizando a forma quadrática ao longo de direções mutuamente conjugadas. Ele precisa de um produto matriz-vetor por passo.

## Direções

As direções de busca são escolhidas de modo a serem conjugadas em relação à matriz. Cada passo é ótimo ao longo de sua direção e nunca prejudica as direções anteriores.

## Recorrência curta

O método precisa apenas do resíduo e da direção atuais, e não de toda a base de Krylov. Isso mantém o armazenamento constante.

## Terminação finita

Em aritmética exata, o método chega à solução em no máximo n passos. O arredondamento costuma atrasar a terminação, então se usa uma tolerância para o resíduo.

Para verificar seu entendimento, escolha direções conjugadas, atualize o resíduo e limite por n passos.

Os gradientes conjugados são o método de Krylov que cabe em uma quantidade fixa de memória.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de seguir adiante. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a fechar, refaça-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
