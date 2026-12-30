# Escolha de um parâmetro de suavização

O parâmetro de suavização define tanto a precisão quanto o condicionamento. Um cronograma (escala) costuma ser melhor do que um valor fixo único.

## O compromisso com a precisão

Um parâmetro pequeno mantém a solução precisa, mas faz o gradiente variar rapidamente. Um parâmetro grande condiciona o problema e borra a resposta.

## Escolher um valor único

Um valor fixo deve equilibrar os dois erros. A melhor escolha fixa costuma escalar com a raiz quadrada da precisão desejada.

## O cronograma

Um cronograma decrescente começa suave e vai se tornando mais preciso ao longo do tempo. Ele alcança alta precisão sem pagar o custo de condicionamento desde a primeira iteração.

Para verificar seu entendimento, multiplique o parâmetro pela constante de Lipschitz, estime o condicionamento e divida o parâmetro pela metade.

O erro proveniente da suavização é linear no parâmetro, enquanto o custo de iteração cresce com o seu inverso. O equilíbrio é o que um cronograma explora.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
