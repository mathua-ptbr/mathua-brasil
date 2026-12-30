# O rotacional em três dimensões

## Três diferenças de derivadas parciais cruzadas

Para um campo \((P, Q, R)\) no espaço, o rotacional é o vetor

\[\left(\frac{\partial R}{\partial y} - \frac{\partial Q}{\partial z},\ \frac{\partial P}{\partial z} - \frac{\partial R}{\partial x},\ \frac{\partial Q}{\partial x} - \frac{\partial P}{\partial y}\right).\]

Cada componente é o rotacional plano do comportamento do campo no plano perpendicular àquele eixo, e é por isso que a fórmula é cíclica: a componente \(z\) é a que vem do plano.

## Interpretando uma componente

Para \((ay, bz, cx)\) as componentes são \(-b\), \(-c\) e \(-a\). Verificando a componente \(x\): a derivada em relação a \(y\) da terceira componente é zero e a derivada em relação a \(z\) da segunda é \(b\), logo a componente é \(-b\).

Vale a pena notar o padrão em vez de memorizá-lo: cada componente combina uma derivada de uma componente posterior com uma de uma componente anterior.

## O que o rotacional mede

O rotacional em um ponto é o eixo e a taxa da rotação local, e é por isso que sua direção importa em três dimensões, onde o rotacional plano era um único número. Um campo com rotacional nulo é um gradiente, em uma região simplesmente conexa, e um campo com divergente nulo é incompressível; um campo pode ter qualquer uma dessas propriedades sem a outra.
