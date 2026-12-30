# A matriz KKT

A matriz KKT reúne a Hessiana da lagrangiana e o jacobiano das restrições em uma única matriz em blocos. Resolver um sistema linear com ela fornece o passo de Newton para um problema com restrições de igualdade, juntamente com os novos multiplicadores. Sua estrutura determina se o passo é único.

## Montando a matriz

Coloque a Hessiana da lagrangiana no bloco superior esquerdo, o jacobiano das restrições no bloco superior direito e sua transposta no bloco inferior esquerdo, com zeros no bloco inferior direito. O lado direito combina o negativo do gradiente e o resíduo das restrições. As convenções de sinal devem ser compatíveis com a definição da lagrangiana.

## Testando a não singularidade

A matriz KKT é não singular quando a Hessiana é positiva definida no núcleo do jacobiano e o jacobiano tem posto linha completo. Um jacobiano com posto deficiente significa que as restrições são dependentes e os multiplicadores não são únicos. Verificar o posto faz parte de verificar o modelo.

## Resolvendo um sistema pequeno

Para um problema pequeno, escreva as equações em blocos e elimine o passo para obter um sistema reduzido nos multiplicadores, depois faça a substituição regressiva. O sistema reduzido tem o tamanho do número de restrições, que muitas vezes é bem menor que o número de variáveis. Essa eliminação é o passo do complemento de Schur.

A matriz KKT é a álgebra linear da otimização com restrições. Seus blocos, seu posto e sua fatoração explicam tanto os passos de Newton quanto as condições sob as quais os multiplicadores são únicos.
