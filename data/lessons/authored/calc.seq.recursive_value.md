# Sequências recursivas

## Definidas pelo que cada termo faz

Uma sequência recursiva enuncia um primeiro termo e uma regra que transforma cada termo no seguinte. Isso é uma definição completa: dados o início e a regra, todo termo posterior fica determinado, embora chegar a um deles signifique percorrer os termos anteriores.

A regra costuma ser escrita com o próximo índice à esquerda, já que descreve um passo e não um valor.

## Iterando

Para encontrar um termo muito adiante, aplique a regra essa quantidade de vezes. A aritmética é repetitiva e exata, e uma tabela dos termos intermediários é o registro natural desse processo.

Para uma regra afim, em que cada termo é um múltiplo do anterior mais uma constante, o crescimento é geométrico após um deslocamento, e é por isso que os termos podem se tornar grandes rapidamente.

## Formas fechadas e recursão

Algumas sequências recursivas têm uma forma fechada que fornece um termo diretamente, e encontrá-la é um problema à parte. A recursão é a definição; a forma fechada é uma conveniência, e nem toda recursão tem uma.

Quando a forma fechada é desconhecida, iterar ainda é uma resposta completa, e é por isso que as definições recursivas são úteis na computação mesmo quando a matemática prefere uma fórmula.
