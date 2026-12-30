# A relação beta-gama

## A integral beta

A integral beta é \(B(p,q) = \int_0^1 t^{p-1}(1-t)^{q-1} dt\), definida para \(p\) e \(q\) positivos. Em \(p = 2\) e \(q = 3\), o integrando é \(t(1-t)^2 = t - 2t^2 + t^3\), cuja integral é \(1/2 - 2/3 + 1/4 = 1/12\). A integral converge porque ambos os extremos permanecem integráveis.

## A relação gama

A relação gama é \(B(p,q) = \Gamma(p)\Gamma(q)/\Gamma(p+q)\). Em \(p = 2\) e \(q = 3\), isso resulta em \(1 \cdot 2/24 = 1/12\), coincidindo com a integral direta. A relação converte uma integral de dois parâmetros em fatoriais quando os argumentos são inteiros. Ela também transforma um produto de valores gama em um único valor beta, e é por isso que uma tabela de uma função serve para a outra.

## Um valor calculado

Um valor calculado: \(B(1/2,1/2) = \Gamma(1/2)^2/\Gamma(1)\). Como \(\Gamma(1/2) = \sqrt{\pi}\) e \(\Gamma(1) = 1\), o valor é \(\pi \approx 3,1416\). A integral direta \(\int_0^1 t^{-1/2}(1-t)^{-1/2} dt\) é imprópria em ambos os extremos e ainda assim é igual a \(\pi\). A substituição \(t = \sin^2\theta\) reduz essa integral à integral de 2 sobre o primeiro quadrante, que é \(\pi\).

Uma resposta completa nomeia a relação, substitui os dados e enuncia o resultado na linguagem do problema. Quando um segundo método estiver disponível, compare os dois resultados antes de prosseguir.
