# Decaimento da taxa de aprendizado

Um passo constante se estabiliza em um piso de ruído. Decair o passo ao longo do tempo abaixa esse piso ao custo de um progresso mais lento no final do treinamento.

## Decaimento por etapas

A taxa é multiplicada por um fator em marcos fixos. É simples de agendar e fácil de raciocinar, mas as quedas são abruptas e os marcos são escolhidos com antecedência.

## Decaimento polinomial

A taxa segue uma lei de potência no número de passos, muitas vezes com expoente entre um meio e um. Fornece uma curva suave e corresponde às taxas usadas em provas de convergência.

## Decaimento exponencial

A taxa cai por um fator constante a cada época. Atinge rapidamente uma precisão desejada e então estagna, razão pela qual costuma ser combinada com um piso ou um reinício com aquecimento.

Para verificar seu entendimento, escolha marcos, escolha um expoente e decaia a cada época.

O agendamento codifica uma crença sobre como o ruído e a curvatura mudam à medida que a iterada se aproxima da solução, e a prova e a prática devem concordar sobre essa crença.

Cada seção acima fornece o raciocínio para uma família de práticas, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se estabilizar, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
