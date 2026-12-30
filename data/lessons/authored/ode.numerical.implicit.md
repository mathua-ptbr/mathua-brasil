# Euler implícito e equações rígidas

O Euler implícito usa a inclinação no próximo ponto. Ele é mais estável que o Euler explícito em equações rígidas.

## Aplicar o passo implícito

A atualização é: y próximo é igual a y mais h f de t mais h e y próximo. A incógnita aparece em ambos os lados. Essa equação implícita deve ser resolvida a cada passo.

## Resolver a equação implícita

Para uma equação linear, a resolução é uma divisão por 1 menos h vezes o coeficiente. Para uma equação não linear, uma iteração de Newton é típica. O trabalho extra por passo compra estabilidade.

## Testar a rigidez

Uma equação rígida tem um modo de decaimento rápido e um modo lento. O Euler explícito precisa de um passo muito pequeno para a estabilidade. O Euler implícito pode dar um passo muito maior e ainda permanecer limitado.

Uma resposta completa enuncia a relação que governa o problema, substitui os valores dados e lê o resultado na linguagem do problema. Quando um segundo método estiver disponível, compare os dois resultados antes de passar para a próxima questão. As três seções formam uma cadeia, e a sequência de prática pede uma família de cada seção, para que o estudante mantenha conectados a definição, o cálculo e a interpretação.
