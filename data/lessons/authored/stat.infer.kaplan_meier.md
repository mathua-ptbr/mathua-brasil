# O estimador de Kaplan-Meier

O estimador de Kaplan-Meier estima uma curva de sobrevivência a partir de dados censurados.

## Calcular um passo de sobrevivência

Em cada tempo de evento, multiplique a probabilidade de sobrevivência atual por um menos os eventos sobre os em risco. As observações censuradas deixam a curva inalterada em seu tempo. O resultado é uma função escada.

## Considerar a censura

Uma observação censurada é removida do conjunto de risco após seu tempo de censura. Ela não conta como um evento. É por isso que a censura reduz o denominador dos em risco sem diminuir a curva diretamente.

## Encontrar a mediana de sobrevivência

A mediana é o primeiro tempo em que a curva atinge um meio. Se a curva nunca atinge um meio, a mediana não é estimável. A mediana é lida no gráfico de escada.

Uma resposta completa enuncia a relação que governa o problema, substitui os valores dados e lê o resultado na linguagem do problema. Quando há um segundo método disponível, compare os dois resultados antes de passar para a próxima questão. As três seções formam uma cadeia, e a sequência de prática pede uma família de cada seção, para que o estudante mantenha conectados a definição, o cálculo e a interpretação.
