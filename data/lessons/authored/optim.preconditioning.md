# Pré-condicionamento

Um pré-condicionador multiplica o sistema por uma inversa aproximada. Um bom pré-condicionador reduz o número de condição e, com ele, o número de iterações.

## A ideia

Resolver um sistema transformado com a mesma solução pode ser mais fácil. O pré-condicionador deve ser barato de aplicar e próximo da inversa da matriz.

## Número de condição

O número de iterações de um método de primeira ordem ou de Krylov cresce com o número de condição. Um pré-condicionador que o reduz diminui a contagem.

## Custo

Cada iteração paga por uma aplicação do pré-condicionador. Um pré-condicionador forte que é caro pode perder para um fraco e barato.

Para verificar seu entendimento, aplique um pré-condicionador, calcule um número de condição e estime o custo de uma aplicação.

O pré-condicionamento é a arte de mudar o problema sem mudar sua resposta.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
