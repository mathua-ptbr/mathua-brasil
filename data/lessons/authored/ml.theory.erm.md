# Minimização do risco empírico

A minimização do risco empírico escolhe a hipótese com a menor perda média na amostra de treino. A generalização depende de quão fielmente essa média acompanha o risco populacional.

## A média

O risco empírico é uma soma de perdas dividida pelo tamanho da amostra. Cada ponto carrega o mesmo peso, a menos que a amostra seja reponderada.

## A perda 0-1

Sob a perda 0-1, o risco empírico é a taxa de classificação incorreta. Multiplicar pelo tamanho da amostra fornece a contagem de erros.

## A lacuna

A lacuna entre o risco empírico e o populacional é controlada pela capacidade. Uma classe mais rica pode levar o risco empírico a zero enquanto amplia a lacuna.

Para verificar sua compreensão, some as perdas, conte os erros e meça a lacuna.

A MRE é a abordagem direta, e a capacidade é o que a faz generalizar.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, redesenhe-a com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
