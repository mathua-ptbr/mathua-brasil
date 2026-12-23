# Sigma-álgebras e eventos

**Sigma-álgebra:** Uma coleção $\mathcal{F}$ de subconjuntos de $\Omega$ é uma sigma-álgebra quando contém $\Omega$, é fechada sob complementação e é fechada sob uniões enumeráveis. Seus membros são chamados de eventos, e uma probabilidade é definida sobre eles.

## Fechada sob as operações de conjunto

Uma vez que $\Omega$ e os complementos estão presentes, o conjunto vazio é um evento. O fechamento sob uniões enumeráveis mais os complementos dá o fechamento sob interseções enumeráveis pela lei de De Morgan, e o fechamento sob diferenças segue disso. Uma sigma-álgebra é, portanto, fechada sob toda operação de conjunto usual realizada um número enumerável de vezes. As duas operações geradoras são os complementos e as uniões enumeráveis; todo o resto é derivado.

## Resolvido: a menor e a maior

A coleção que contém apenas $\Omega$ e o conjunto vazio é sempre uma sigma-álgebra, e é a menor delas. O conjunto das partes de $\Omega$ também é sempre uma sigma-álgebra, e é a maior. Para um espaço amostral finito, o conjunto das partes é a escolha usual, porque todo subconjunto é um padrão de resultados que um modelo pode querer medir.

## Por que a mensurabilidade importa

Em um espaço amostral não enumerável, como a reta real, o conjunto das partes é grande demais para que uma probabilidade bem comportada seja definida sobre todo subconjunto. A sigma-álgebra de Borel, gerada pelos intervalos, é o compromisso padrão: ela contém todo conjunto que um cálculo nomeia e carrega a medida uniforme. Um conjunto fora da sigma-álgebra simplesmente não é um evento, e é por isso que a mensurabilidade é uma precondição para atribuir uma probabilidade.
