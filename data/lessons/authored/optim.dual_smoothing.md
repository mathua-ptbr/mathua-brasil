# Suavização de um problema dual

Um problema dual costuma ser não suave porque um máximo sobre alternativas discretas cria um bico. Adicionar um termo fortemente convexo o suaviza, transformando-o em um problema diferenciável.

## Por que o dual é irregular

O dual é um mínimo sobre os multiplicadores de um máximo sobre as variáveis primais. Trocar a ordem deixa um máximo de funções lineares, que apresenta bicos.

## O termo de suavização

Um pequeno termo fortemente convexo torna o dual suavizado estritamente convexo e diferenciável. O parâmetro de suavização controla o quanto ele se desloca.

## A temperatura

O termo de suavização age como uma temperatura na mecânica estatística. Uma temperatura alta borra os bicos e uma baixa os mantém acentuados.

Para verificar seu entendimento, calcule o dual irregular, compute as probabilidades e compare os valores suavizado e irregular.

O ótimo suavizado é próximo do ótimo verdadeiro, com um erro da ordem do parâmetro de suavização. O gradiente é lipschitziano com uma constante definida pelo mesmo parâmetro.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
