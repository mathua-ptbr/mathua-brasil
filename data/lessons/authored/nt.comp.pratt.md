# Certificados de Pratt

Um certificado de Pratt prova a primalidade exibindo uma raiz primitiva e certificando recursivamente os fatores de p menos um. Ele transforma a primalidade em uma pequena árvore de prova.

## O certificado

O provador fornece uma raiz primitiva g e a fatoração de p menos um. Para cada fator primo q, o provador também fornece um certificado de que q é primo.

## A verificação

O verificador checa que g tem ordem p menos um testando as potências em cada fator primo. A recursão termina nos primos pequenos.

## O tamanho

O comprimento do certificado é governado pelo número de fatores primos dos predecessores. Cadeias suaves dão provas curtas.

Para verificar seu entendimento, exiba uma raiz primitiva, confira a ordem e conte os fatores.

Os certificados de Pratt tornam a primalidade verificável em tempo polinomial, com a recursão levando a prova até os primos da base.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, refaça-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
