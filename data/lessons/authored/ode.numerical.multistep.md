# Métodos de múltiplos passos

Um método de múltiplos passos usa vários valores anteriores da solução para avançar um passo. Os métodos de Adams-Bashforth são explícitos e os métodos de Adams-Moulton são implícitos.

## Aplicar a fórmula de múltiplos passos

A atualização de Adams-Bashforth de dois passos é: y próximo é igual a y mais h vezes três meios f índice n menos um meio f índice n menos 1. A inclinação anterior é armazenada do último passo. A fórmula é uma média ponderada das inclinações recentes.

## Determinar a ordem

A ordem é a potência de h no termo principal do erro local. Adams-Bashforth com k passos tem ordem k. Uma ordem mais alta exige mais histórico, mas fornece um erro menor.

## Verificar a estabilidade zero

As raízes do primeiro polinômio característico devem estar dentro ou sobre a circunferência unitária. Uma raiz fora da circunferência torna o método instável. Uma raiz dupla sobre a circunferência também reprova no teste de estabilidade estrita.

Uma resposta completa enuncia a relação que governa o problema, substitui os valores dados e lê o resultado na linguagem do problema. Quando um segundo método estiver disponível, compare os dois resultados antes de passar para a próxima questão. As três seções formam uma cadeia, e a sequência de exercícios pede uma família de cada seção, para que o estudante mantenha conectados a definição, o cálculo e a interpretação.
