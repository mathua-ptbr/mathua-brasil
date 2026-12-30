# O Número de Condição de um Problema

**Número de condição:** o fator pelo qual uma pequena variação relativa nos dados pode ser amplificada em uma variação relativa na resposta, uma propriedade do problema e não de qualquer algoritmo.

## Sensibilidade da resposta

Um problema é bem condicionado quando uma pequena perturbação relativa em seus dados altera a resposta apenas um pouco, e mal condicionado quando pode alterar bastante a resposta. O número de condição torna isso quantitativo. Ele depende apenas do problema, de modo que nenhum algoritmo engenhoso pode eliminá-lo; um bom algoritmo só pode evitar acrescentar erro por cima.

## Resolvido: elevar a uma potência

Para a função que eleva seu argumento à potência n, o número de condição relativo é o tamanho de x vezes a derivada dividido pelo tamanho da função. O x se cancela, restando n. Elevar ao quadrado é, portanto, bem condicionado perto de um valor de ordem um, enquanto elevar à vigésima potência multiplica qualquer erro relativo na entrada por vinte.

## Condicionamento não é estabilidade

Um problema mal condicionado tem respostas sensíveis mesmo quando resolvido exatamente, enquanto um algoritmo instável acrescenta erro evitável a um problema que pode ser perfeitamente bem condicionado. As duas ideias se combinam de forma multiplicativa: o erro relativo computado é aproximadamente o número de condição vezes o erro reverso do algoritmo. Separá-los indica se você deve mudar o problema ou o método.
