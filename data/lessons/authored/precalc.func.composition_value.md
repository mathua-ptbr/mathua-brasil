# Composição de funções

## De dentro para fora

A composição \((f \circ g)(x)\) significa \(f(g(x))\): aplique \(g\) primeiro e depois \(f\). A ordem das letras é o inverso da ordem das operações, o que é o erro mais comum ao ler uma composição.

Para \(f(x) = 2x + 1\) e \(g(x) = 3x - 4\), a composição em \(x = 2\) é \(g(2) = 2\) e depois \(f(2) = 5\), logo \((f \circ g)(2) = 5\).

## A ordem importa

A composição não é comutativa em geral: \((f \circ g)\) e \((g \circ f)\) são funções diferentes, e uma pode existir enquanto a outra não, já que a imagem da função interna precisa estar contida no domínio da função externa.

Essa condição sobre o domínio é o que torna a composição mais difícil que a multiplicação: duas funções sempre podem ser multiplicadas, mas nem sempre podem ser compostas.

## Composição e inversas

Compor uma função com sua inversa resulta na identidade, em qualquer ordem: \(f(f^{-1}(x)) = x\) e \(f^{-1}(f(x)) = x\). Essa é a definição de inversa enunciada como uma composição, e é assim que se verifica uma inversa.

A composição de duas funções injetoras é injetora, e sua inversa é a composição das inversas na ordem oposta, que é a regra para desfazer uma cadeia de operações escrita na linguagem das funções.
