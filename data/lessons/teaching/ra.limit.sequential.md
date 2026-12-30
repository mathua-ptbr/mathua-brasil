# O Critério Sequencial

**Critério sequencial:** uma função tem limite L em um ponto exatamente quando, para toda sequência que se aproxima desse ponto mas nunca é igual a ele, a sequência correspondente de valores da função se aproxima de L.

## Redução a sequências

O critério sequencial converte uma afirmação sobre o limite em um ponto em uma afirmação sobre limites de sequências. Ele diz que o limite da função é L exatamente quando toda sequência de entradas que se aproxima do ponto, sem nenhum termo igual ao ponto, produz uma sequência de saídas que se aproxima de L. Isso permite que todo teorema sobre limites de sequências seja transferido para limites de funções, e é a maneira padrão de provar que um candidato não é o limite.

## Provar que um limite não existe

A contrapositiva é a ferramenta principal para mostrar que um limite não existe. Exiba uma sequência que se aproxima do ponto cujas saídas não se aproximam do candidato, ou duas sequências que se aproximam do ponto cujas sequências de saídas têm limites diferentes. Por exemplo, uma função que é igual a menos um de um lado de um ponto e a um do outro lado tem sequências que se aproximam pelos dois lados com limites de saída diferentes, de modo que o limite bilateral não existe, ainda que cada limite lateral exista.

## Continuidade em um ponto

O mesmo critério descreve a continuidade: uma função é contínua em um ponto quando o limite nesse ponto é igual ao valor da função no ponto e, pelo critério sequencial, isso acontece exatamente quando toda sequência que se aproxima do ponto é levada a uma sequência que se aproxima do valor. Assim, a continuidade é a afirmação de que a função comuta com a passagem ao limite ao longo de sequências. Essa visão sequencial da continuidade costuma ser mais fácil de aplicar do que a definição épsilon-delta e é usada para provar a álgebra da continuidade.
