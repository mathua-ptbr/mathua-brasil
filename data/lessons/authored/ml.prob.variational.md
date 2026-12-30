# Inferência variacional

A inferência variacional substitui uma posterior intratável pelo membro mais próximo de uma família mais simples. A proximidade é medida pela divergência de Kullback-Leibler, e o limite inferior da evidência transforma a minimização em maximização.

## O limite inferior da evidência

O limite é o logaritmo da verossimilhança esperado menos a divergência em relação à priori. Ambos os termos são esperanças sob a posterior aproximada.

## A lacuna

A diferença entre o logaritmo da evidência e o limite é a divergência da aproximação em relação à posterior verdadeira. Essa lacuna é não negativa.

## Otimização

Os gradientes do limite são estimados por amostragem da aproximação. O truque da reparametrização move a aleatoriedade para fora dos parâmetros.

Para verificar sua compreensão, nomeie os dois termos, declare a lacuna e amostre a aproximação.

A inferência variacional troca a exatidão por um limite que pode ser otimizado.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, refaça-a com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
