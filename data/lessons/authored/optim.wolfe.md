# As condições de Wolfe

As condições de Wolfe combinam decréscimo suficiente com uma condição de curvatura. A primeira garante progresso; a segunda garante que o passo é longo o bastante para que a inclinação tenha se achatado de forma apreciável. Juntas, elas garantem que uma atualização quasi-Newton baseada no passo mantenha sua aproximação de curvatura positiva definida.

## Testando a condição de curvatura

A condição de curvatura compara a inclinação no ponto de teste com a inclinação no ponto atual, escalada por uma constante próxima de um. Ela exige que a nova inclinação seja pelo menos essa fração da inclinação antiga, o que descarta passos que param em uma parte íngreme da descida. O teste precisa do gradiente no ponto de teste.

## Testando ambas as condições

Um passo é aceitável segundo Wolfe quando satisfaz a desigualdade de decréscimo e a desigualdade de curvatura ao mesmo tempo. Os intervalos de tamanhos aceitáveis podem ser vazios para algumas constantes, e é por isso que as constantes são escolhidas com uma folga entre elas. Verificar ambas é duas desigualdades e um gradiente extra.

## Escolhendo um passo válido

Uma busca por bracketing encontra um intervalo que contém tamanhos aceitáveis e, em seguida, o encolhe mantendo o bracket. O resultado satisfaz ambas as condições por construção. Para uma quadrática, o passo que minimiza exatamente satisfaz ambas as condições para quaisquer constantes admissíveis, o que é uma verificação útil de uma implementação.

A condição de curvatura é o que torna uma busca linear compatível com o BFGS. Ela custa um gradiente extra e compra uma atualização de curvatura estável.
