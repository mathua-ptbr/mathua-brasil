# Forma padrão de programação linear

A forma padrão escreve um programa linear com objetivo de minimização, restrições de igualdade e variáveis não negativas. Qualquer programa linear pode ser reescrito dessa forma adicionando variáveis de folga, dividindo variáveis livres e invertendo o sinal de um objetivo de maximização. A reescrita é mecânica, e é o que permite que um único solver aceite todos os modelos.

## Convertendo um modelo

Transforme um objetivo de maximização em um de minimização negando seus coeficientes. Transforme uma inequação em uma igualdade adicionando uma variável de folga com o sinal correto. Substitua uma variável livre pela diferença de duas variáveis não negativas. Cada movimento altera a matriz e mantém o mesmo conjunto de valores atingíveis para o objetivo.

## Lendo a matriz

A matriz de restrições tem uma linha por igualdade e uma coluna por variável, incluindo as folgas. O lado direito é não negativo na forma padrão. A linha do objetivo lista os custos de cada coluna. Ler a matriz de volta para um modelo é uma verificação de que a conversão preservou o significado.

## Contando variáveis básicas

Uma solução básica zera variáveis suficientes para que o sistema quadrado restante possa ser resolvido. O número de variáveis básicas é igual ao número de restrições de igualdade, e o número de variáveis não básicas é o total de colunas menos esse número. Essa contagem é o que torna o método simplex finito: há um número finito de bases.

A forma padrão é a interface entre um modelo e um solver. Converter corretamente é pré-requisito para toda afirmação de dualidade e de simplex que se segue.
