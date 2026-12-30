# A formulação primal-dual de sela

Um problema convexo com restrições torna-se um problema de sela por meio de sua lagrangiana. A variável primal minimiza e o multiplicador maximiza, e o ponto de sela é exatamente o par ótimo primal-dual quando vale a dualidade forte.

## A lagrangiana como função de sela

A lagrangiana é convexa na variável primal para multiplicadores fixos e afim nos multiplicadores para uma variável primal fixa. Isso a torna convexa-côncava, que é a estrutura de que a teoria de sela precisa.

## Recuperando o ótimo

Em um ponto de sela, a coordenada primal resolve o problema com restrições e a coordenada do multiplicador é um certificado dual ótimo. A folga complementar aparece como a condição de que o multiplicador se anula onde a restrição está folgada.

## Por que a reformulação ajuda

A forma de sela remove a restrição da atualização e a substitui por um passo de gradiente sobre o multiplicador. Isso torna os métodos de primeira ordem aplicáveis a problemas com restrições sem uma resolução interna, ao custo de uma dinâmica de duas escalas de tempo.

Para verificar sua compreensão, mantenha a convexidade no bloco primal, leia a coordenada primal e mova a restrição para uma atualização.

A formulação de sela transforma uma restrição em uma segunda variável, e o preço é que a convergência agora depende do equilíbrio entre os dois blocos.
