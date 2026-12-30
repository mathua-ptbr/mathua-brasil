# Dualidade fraca

A dualidade fraca diz que o objetivo dual em qualquer ponto viável do dual é no máximo o objetivo primal em qualquer ponto viável do primal. Ela vale sem convexidade e sem qualificações de restrição, o que a torna a desigualdade mais confiável em otimização. Seu uso prático é como regra de parada: uma lacuna pequena certifica a quase-otimalidade.

## Comparando cotas

Calcule o objetivo primal em um ponto viável e a função dual em um vetor de multiplicadores viável. A dualidade fraca garante que o segundo número não é maior. A diferença é a lacuna de dualidade nesse par, e ela limita o quão longe o ponto viável pode estar do ótimo.

## Testando um par viável do dual

Um vetor de multiplicadores é viável no dual quando suas restrições de sinal correspondem às direções das restrições do primal. Dado esse vetor, o valor dual pode ser calculado, e ele não deve exceder nenhum valor primal viável. Uma violação significa que um dos dois pontos não é viável ou que o dual foi transcrito incorretamente.

## Lendo o sinal da lacuna

A lacuna é não negativa por construção. Uma lacuna calculada negativa, portanto, indica um erro, não uma descoberta. Uma lacuna nula com ambos os pontos viáveis certifica que ambos são ótimos, o que é a conclusão mais forte possível a partir de um único par.

A dualidade fraca é um certificado gratuito. Ela não precisa de convexidade, de solver nem de teoria de convergência, apenas de viabilidade em ambos os lados e de uma avaliação.
