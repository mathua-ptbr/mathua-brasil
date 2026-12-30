# Erro absoluto e relativo

**Erro:** o erro absoluto é o tamanho da diferença entre uma aproximação e o valor verdadeiro, e o erro relativo o divide pelo tamanho do valor verdadeiro.

## Duas medidas de erro

O erro absoluto é $|\hat{x} - x|$, a distância simples entre a aproximação e a verdade. O erro relativo é essa distância dividida por $|x|$, o valor verdadeiro, o que remove as unidades e torna o número comparável entre escalas. Um quilômetro de erro absoluto é enorme ao medir um chip de computador e pequeno ao medir um planeta, então o erro relativo costuma ser o que importa.

## Resolvido: uma medida arredondada

Uma grandeza com valor verdadeiro mil é aproximada por novecentos e noventa e nove. O erro absoluto é um, e o erro relativo é um dividido por mil, que é 0,001. Aproximar quinhentos por quinhentos e cinco dá um erro absoluto de cinco e um erro relativo de cinco sobre quinhentos, que é 0,01, dez vezes maior que o primeiro.

## Por que o erro relativo é o padrão

Arredondar para um número fixo de algarismos significativos mantém o erro relativo limitado e permite que o erro absoluto cresça com o tamanho do número. A análise numérica, portanto, mede a precisão em termos relativos em quase todos os casos. Um algoritmo é considerado bom quando seu erro relativo permanece próximo do épsilon de máquina, e não quando seu erro absoluto é pequeno em alguma unidade fixa.
