# BERT e pré-treinamento

**BERT:** um codificador transformer bidirecional pré-treinado com modelagem de linguagem mascarada (MLM) mais predição de próxima sentença (NSP), e depois ajustado finamente por tarefa. A versão base tem 12 camadas, a large tem 24; o RoBERTa posteriormente removeu a NSP.

## Resolvido: mascarando um lote

Tome 100 tokens com a taxa padrão de máscara de 15 por cento:
1. Escolha $0.15\cdot 100 = 15$ tokens para mascarar.
2. Dos 15, aproximadamente 12 se tornam [MASK], 2 se tornam tokens aleatórios, 1 permanece inalterado; a mistura impede que o modelo "trapaceie" com o token de máscara.
3. A perda prevê apenas aqueles 15 originais: o contexto bidirecional (ambos os lados) informa cada previsão.

Assim, a MLM transforma texto bruto em supervisão: esconda tokens, preveja-os a partir do entorno completo, sem necessidade de rótulos.

## Resolvido: pré-treinar e depois ajustar finamente

Tome o BERT base pré-treinado na Wikipédia e no BookCorpus:
1. O pré-treinamento aprende linguagem geral: sintaxe, fatos, relações entre palavras; é caro, feito uma única vez.
2. O ajuste fino no SQuAD troca por uma cabeça de perguntas e respostas e treina todos os pesos por mais algumas épocas; é barato, por tarefa.
3. A mesma base se adapta a classificação, NER ou inferência textual mudando apenas a cabeça e os dados.

Assim, o pré-treinamento amortiza o conhecimento linguístico entre tarefas: uma grande execução não supervisionada, muitas pequenas adaptações supervisionadas.

## Quando a NSP desaparece

Ablações mostraram que a NSP quase não ajudava: o RoBERTa a removeu, treinou por mais tempo com mais dados e mascaramento dinâmico, e obteve pontuações mais altas. Pré-treine com MLM em escala; trate objetivos auxiliares como culpados até que se prove o contrário.
