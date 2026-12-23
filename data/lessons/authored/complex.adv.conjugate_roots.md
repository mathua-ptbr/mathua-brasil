# Raízes conjugadas de polinômios reais

Um polinômio com coeficientes reais que tem \(3 - 2i\) como raiz também deve ter \(3 + 2i\) como raiz. A razão é que a conjugação comuta com a aritmética real, e isso força as raízes não reais a aparecerem em pares.

## Por que os pares aparecem

Para um polinômio \(p\) com coeficientes reais, \(p(\bar z) = \overline{p(z)}\): conjugar a entrada conjuga a saída, porque os coeficientes não se alteram pela conjugação. Assim, se \(p(z_0) = 0\), então \(\overline{p(z_0)} = 0\), que é \(p(\bar z_0) = 0\).

O par, portanto, não é uma coincidência do exemplo, mas um teorema. Apenas o par com a mesma parte real e a parte imaginária oposta se qualifica; \(-3 + 2i\) não é forçado por \(3 - 2i\).

## Multiplicidade e grau

O emparelhamento preserva a multiplicidade: se \(z_0\) é raiz de multiplicidade \(k\), então \(\bar z_0\) também é, porque a fatoração sobre os reais emparelha \((z - z_0)(z - \bar z_0) = z^2 - 2\operatorname{Re}(z_0) z + |z_0|^2\), um quadrático real.

Assim, um polinômio real se fatora em fatores lineares para suas raízes reais e quadráticos reais irredutíveis para seus pares conjugados, que é a versão do teorema fundamental da álgebra que permanece dentro dos reais.

## Contando raízes

Um polinômio real de grau ímpar tem pelo menos uma raiz real, porque as raízes não reais vêm em pares e não podem explicar uma contagem ímpar. Um polinômio de grau quatro com duas raízes não reais tem, portanto, duas raízes reais, contadas com multiplicidade.

Essa contagem muitas vezes é suficiente para responder a uma pergunta sem encontrar nenhuma raiz: o grau menos o número de raízes não reais, cada uma contada duas vezes, é o número de raízes reais.
