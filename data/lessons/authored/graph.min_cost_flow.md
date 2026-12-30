# Fluxo de custo mínimo

Um fluxo de custo mínimo envia uma quantidade necessária da fonte ao sumidouro com o menor custo total, respeitando capacidades e preços por unidade em cada aresta.

## O custo

Para um fluxo \(f\) e custos de aresta \(c_e\), o custo total é \(\sum_e c_e f_e\). O problema minimiza essa soma sujeita às restrições de capacidade e à conservação em todos os vértices, exceto na fonte e no sumidouro.

## Custos residuais

Enviar fluxo ao longo de uma aresta cria uma aresta residual na direção oposta com custo \(-c_e\). Custos residuais negativos indicam que um redirecionamento pode reduzir o total, e é por isso que os caminhos mais curtos sucessivos precisam de custos reduzidos ou potenciais.

## Otimalidade

Um fluxo viável com o valor exigido é ótimo exatamente quando a rede residual não contém nenhum ciclo de custo negativo. A condição de ciclo é o análogo, para fluxos, da folga complementar.

Para verificar seu entendimento, multiplique o fluxo pelo custo unitário, inverta uma aresta e construa a rede residual.

A capacidade e a conservação fixam os fluxos viáveis, e a função de custo escolhe o mais barato.
