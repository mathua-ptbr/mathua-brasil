# Relaxação lagrangiana para programas inteiros

A relaxação lagrangiana move restrições difíceis para a função objetivo com multiplicadores. O problema inteiro relaxado costuma ser fácil, e seu valor limita o problema original para quaisquer multiplicadores não negativos.

## A relaxação

Cada restrição relaxada contribui com seu resíduo multiplicado por um multiplicador para a função objetivo. Para uma minimização com uma restrição de menor ou igual, o multiplicador é não negativo, e o valor relaxado é uma cota inferior.

## Escolher o que relaxar

As restrições que acoplam as variáveis são as que vale a pena relaxar, porque o problema restante geralmente se decompõe. Relaxar demais enfraquece a cota e relaxar de menos deixa o problema difícil.

## Recuperar a viabilidade

A solução relaxada geralmente viola alguma restrição relaxada. Uma heurística de reparo a transforma em um ponto inteiro viável, e a lacuna entre esse ponto e a cota mede a qualidade da relaxação.

Para verificar sua compreensão, atribua um preço a cada restrição relaxada, mire as restrições de acoplamento e repare o ponto relaxado.

A relaxação lagrangiana proporciona um subproblema fácil e uma cota, e a busca pelos multiplicadores é o que converte a cota em uma cota utilizável.
