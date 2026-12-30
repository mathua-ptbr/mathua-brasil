# Transformers para PLN

**Transformer para texto:** autoatenção sobre embeddings de tokens mais codificações posicionais, empilhados em camadas com múltiplas cabeças. A ordem vem apenas das codificações; a atenção em si é equivariante à permutação.

## Resolvido: por que a ordem precisa de codificação

Considere as frases "cachorro morde homem" e "homem morde cachorro" com embeddings de tokens idênticos:
1. Sem codificação posicional, a autoatenção vê o mesmo multiconjunto de tokens em ambas, as saídas se reordenam com as entradas, então as duas frases recebem a mesma representação a menos da ordem.
2. Adicione codificações senoidais: os marcadores de posição 1, 2, 3 diferem, então "cachorro" como sujeito versus objeto entra em consultas diferentes.
3. O modelo agora separa agente de paciente, a ordem das palavras torna-se visível para a atenção.

Portanto, as codificações carregam toda a informação sequencial: remova-as e o transformer é um modelo de saco de palavras.

## Resolvido: dimensões do BERT base

Considere o BERT base: 12 camadas, largura oculta 768, 12 cabeças:
1. Dimensão por cabeça: $768/12 = 64$, cada cabeça atende em um subespaço de 64 dimensões.
2. A matriz de atenção de uma camada sobre 512 tokens é $512\times 512$: cerca de 262000 pesos por cabeça por camada.
3. Doze cabeças vezes 12 camadas rederivam relações (sintaxe, correferência, concordância) em subespaços paralelos.

Assim, a largura se divide entre as cabeças, a profundidade empilha relações: as dimensões orçam a expressividade, as cabeças dividem o trabalho.

## Quando o decodificador mascara

A geração não deve ver o futuro: o decodificador aplica uma máscara causal que zera a atenção para posições posteriores, tornando a predição autorregressiva. Os codificadores (estilo BERT) dispensam a máscara e leem em ambas as direções, compreensão bidirecional, mas sem geração.
