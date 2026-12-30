# Integrais impróprias com integrandos ilimitados

## Um integrando ilimitado

Um integrando pode ser ilimitado em um extremo e ainda assim ter área finita. Para \(\int_0^1 x^{-1/2} dx\) a primitiva é \(2\sqrt{x}\), então a integral de \(a\) a 1 é \(2 - 2\sqrt{a}\), que tende a 2 quando \(a\) cai para zero. A área sob o pico é finita.

## O teste da comparação

O teste da comparação resolve a maioria dos casos. Se \(f\) está entre 0 e \(g\) perto do ponto problemático e a integral de \(g\) converge, então a integral de \(f\) também converge. No intervalo de 0 a 1 vale a cota \(x^{-1/2}/(1+x) \le x^{-1/2}\). A integral maior é 2, então a menor também converge.

## Quando a integral converge

Para \(x^{-p}\) em zero o teste é \(p < 1\). Os casos diferem acentuadamente: \(\int_0^1 x^{-1/2} dx = 2\) converge, enquanto \(\int_0^1 x^{-1} dx\) diverge, pois o valor de \(a\) a 1 é \(-\ln a\), que é 6,9078 em \(a = 0,001\). O limiar \(p = 1\) é o caso divergente.

Uma resposta completa nomeia a relação, substitui os dados e enuncia o resultado na linguagem do problema. Quando um segundo método estiver disponível, compare os dois resultados antes de prosseguir.
