# Teorema de Morera

## A recíproca de Cauchy

O teorema de Morera é a recíproca do teorema de Cauchy. Se uma função é contínua em um domínio e sua integral sobre todo triângulo contido no domínio é zero, então a função é analítica. O teorema de Cauchy diz que funções analíticas têm essa propriedade; Morera diz que a propriedade as caracteriza.

A hipótese sobre os triângulos é conveniente porque triângulos são convexos e a demonstração pode usar uma primitiva. Defina uma primitiva integrando a partir de um ponto base fixo ao longo de um caminho. A condição sobre os triângulos torna a integral independente do caminho, e a primitiva resultante tem derivada igual à função original.

Uma vez que existe uma primitiva, a função original é a derivada de uma função analítica, logo é analítica. Esse argumento também mostra que o teorema de Morera implica a existência de primitivas em domínios simplesmente conexos. A condição sobre os triângulos é um substituto local para a conexidade simples.

## Triângulos e analiticidade

O teorema precisa apenas da condição sobre os triângulos, não da integral sobre toda curva fechada. Em um domínio convexo, toda curva poligonal fechada pode ser decomposta em triângulos, de modo que a condição sobre os triângulos se estende a todas as curvas fechadas. É por isso que os triângulos são os blocos de construção adequados.

A continuidade é essencial. Uma função que não é contínua pode ter integrais nulas sobre triângulos e ainda assim não ser analítica. A demonstração usa a continuidade para comparar a primitiva com um quociente de diferenças, e sem ela o argumento de limite se desfaz.

Morera é frequentemente usado para provar que o limite de funções analíticas é analítico. Se uma sequência converge uniformemente sobre conjuntos compactos, o limite é contínuo, e suas integrais sobre triângulos são limites das integrais das aproximantes. Cada aproximante tem integral nula sobre triângulos pelo teorema de Cauchy, logo o limite também tem.

## Usando Morera

Para aplicar Morera, verifique primeiro a continuidade e, em seguida, mostre que a integral sobre todo triângulo se anula. Na prática, mostra-se que a função é um limite uniforme de funções analíticas, ou que ela tem uma primitiva. Ambos os caminhos são comuns em teoremas de convergência e em construções de funções analíticas por séries.

Morera também prova que uma função contínua com derivadas parciais contínuas que satisfazem as equações de Cauchy-Riemann é analítica. A integral sobre o triângulo pode ser convertida em uma integral de contorno, e as equações de Cauchy-Riemann tornam o integrando exato, de modo que a integral se anula.

Uma questão típica de prova fornece uma definição por partes e pergunta se a função é analítica em uma junção. Morera pode estabelecer a analiticidade em cada parte, mas a continuidade e a coincidência das derivadas na junção exigem verificações separadas. O teorema não substitui essas verificações.
