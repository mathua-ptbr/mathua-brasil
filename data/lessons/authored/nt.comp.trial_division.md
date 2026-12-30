# Divisão por tentativa

A divisão por tentativa testa a divisibilidade por cada primo até a raiz quadrada. É a referência contra a qual todo método de fatoração mais rápido é medido.

## O limite

Um número composto tem um fator no máximo igual à sua raiz quadrada. Testar além desse limite não pode encontrar um novo fator, então a busca para ali.

## A contagem

O número de divisões por tentativa é o número de primos até o limite, não o próprio limite. Peneirar os primos primeiro é o que torna a contagem pequena.

## Quando ela vence

A divisão por tentativa é rápida para números com um fator pequeno e inútil para semiprimos com dois fatores grandes. Essa divisão é o motivo pelo qual algoritmos híbridos começam por ela.

Para verificar seu entendimento, calcule a raiz quadrada, peneire os primos e teste um fator pequeno.

A divisão por tentativa é completa, mas lenta, e seu limite da raiz quadrada é o primeiro fato que todo outro método de fatoração melhora.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem das operações, não uma aproximação.
