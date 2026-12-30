# Correção de inércia

Um passo de região de confiança precisa que a Hessiana reduzida seja positiva definida. A correção de inércia desloca a Hessiana até que a fatoração KKT reporte o número correto de autovalores negativos.

## O teste de inércia

Uma fatoração simétrica fornece o número de autovalores positivos, negativos e nulos da matriz deslocada. O passo é um passo de descida somente quando a Hessiana reduzida tem a inércia esperada.

## O deslocamento

Se a inércia estiver errada, o bloco primal é deslocado por um múltiplo positivo da identidade e a fatoração é repetida. O deslocamento é aumentado até que a inércia corresponda, de modo que o passo se aproxima de uma direção de gradiente no pior caso.

## O compromisso

Um deslocamento grande produz um passo curto e seguro e um progresso lento. Uma atualização adaptativa que aumenta o deslocamento em caso de falha e o diminui em caso de sucesso mantém o método próximo de um passo de Newton puro quando o problema permite.

Para verificar seu entendimento, fatore a matriz KKT, adicione um múltiplo da identidade e encurte o passo.

A correção de inércia é o mecanismo que mantém um método de Newton com restrições em movimento quando o modelo local não é convexo.
