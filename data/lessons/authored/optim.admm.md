# ADMM

O método dos multiplicadores de direções alternadas divide um problema em dois blocos e alterna entre eles com uma atualização dual.

## A divisão

Uma nova variável copia o primeiro bloco e uma restrição de igualdade liga os dois. A divisão torna cada bloco fácil isoladamente.

## Os passos

Um passo minimiza sobre o primeiro bloco, um sobre o segundo, e um atualiza a variável dual. O segundo passo frequentemente tem forma fechada.

## A penalidade

Uma penalidade quadrática mantém os dois blocos próximos. Uma penalidade grande impõe a concordância rapidamente e pode desacelerar o primeiro bloco, então a escolha é um compromisso.

Para verificar seu entendimento, escreva a restrição de cópia, minimize um bloco e escolha uma penalidade.

O ADMM é o lagrangiano aumentado com a minimização dividida em partes fáceis.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a convergir, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
