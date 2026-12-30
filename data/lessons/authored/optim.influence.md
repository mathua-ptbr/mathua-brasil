# Funções de influência

Uma função de influência estima como um modelo ajustado mudaria se um ponto de treinamento fosse reponderado. Ela usa a inversa da matriz hessiana da perda empírica para transformar uma pequena perturbação nos dados em uma perturbação nos parâmetros.

## A estimativa

A mudança nos parâmetros é aproximadamente o negativo da inversa da matriz hessiana aplicada ao gradiente do ponto perturbado. A matriz hessiana é calculada nos parâmetros ajustados e o gradiente, no ponto que está sendo removido.

## A resolução do sistema linear

A inversa da matriz hessiana nunca é formada. Uma resolução por gradiente conjugado calcula o produto necessário para um valor de influência, e a mesma fatoração serve para muitos pontos.

## As ressalvas

A estimativa pressupõe que a perda seja duas vezes diferenciável e que a perturbação seja pequena. Ela não é confiável para modelos não convexos, para pontos que alteram o conjunto ativo e para ajustes com regularização forte.

Para verificar seu entendimento, perturbe um ponto, use o gradiente conjugado e exija diferenciabilidade.

Uma função de influência é uma resposta de primeira ordem a uma pergunta contrafactual sobre o conjunto de treinamento, e sua confiabilidade é limitada pelo modelo quadrático local.
