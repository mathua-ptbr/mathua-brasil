# Quadratura Adaptativa

**Quadratura adaptativa:** refine a malha apenas onde o erro estimado é grande, concentrando esforço onde o integrando é difícil e nenhum onde ele é fácil.

## Concentrando esforço onde ele é necessário

Uma malha uniforme superestima o trabalho necessário em trechos suaves e o subestima próximo a características acentuadas. Uma rotina adaptativa estima o erro local em cada subintervalo e divide apenas aqueles que excedem sua parcela da tolerância. O resultado é precisão próximo às características difíceis sem desperdiçar amostras nas partes planas.

## Resolvido: uma estimativa de erro local

Uma estimativa comum compara duas regras de ordens diferentes no mesmo subintervalo, como a de Simpson e a do trapézio. A diferença entre elas é um limitante prático para o erro da mais simples. Se essa diferença for pequena, o subintervalo é aceito; se for grande, o subintervalo é dividido e as duas metades são testadas por sua vez.

## Por que compensa

Rotinas adaptativas são a ferramenta padrão para integrandos com picos localizados, singularidades nos extremos ou outras características que uma malha uniforme suavizaria. Elas atingem uma tolerância solicitada com muito menos avaliações do que uma regra uniforme no mesmo problema. Seu custo está na contabilidade e na recursão, razão pela qual problemas simples ainda usam uma regra composta fixa.
