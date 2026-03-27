"""
AI Service — FastAPI application that wraps the OpenAI API to provide
German language learning features: sentence generation and grammar analysis.
"""

from __future__ import annotations

import os
from typing import Literal

from dotenv import load_dotenv
from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from openai import AsyncOpenAI
from pydantic import BaseModel, Field

load_dotenv()

app = FastAPI(title="German Learning AI Service", version="1.0.0")

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_methods=["*"],
    allow_headers=["*"],
)

client = AsyncOpenAI(api_key=os.getenv("OPENAI_API_KEY", ""))


# ---------------------------------------------------------------------------
# Request / Response schemas
# ---------------------------------------------------------------------------


class AnalysisRequest(BaseModel):
    text: str = Field(..., min_length=1, max_length=500)
    mode: Literal["sentence", "grammar"] = "sentence"


class SentenceResult(BaseModel):
    german_sentence: str
    translation: str
    word_translation: str
    notes: str


class WordBreakdown(BaseModel):
    token: str
    translation: str
    part_of_speech: str


class GrammarResult(BaseModel):
    translation: str
    explanation: str
    breakdown: list[WordBreakdown]


class AnalysisResponse(BaseModel):
    input_text: str
    mode: str
    result: SentenceResult | GrammarResult


class GenerateWordRequest(BaseModel):
    difficulty: Literal[1, 2, 3] = 1


class GenerateWordResponse(BaseModel):
    german_word: str
    translation: str
    example_sentence: str
    notes: str


# ---------------------------------------------------------------------------
# Prompts
# ---------------------------------------------------------------------------

SENTENCE_SYSTEM_PROMPT = """
You are a German language tutor. Given a German word or phrase, respond ONLY
with a valid JSON object matching this exact schema:
{
  "german_sentence": "<example sentence using the word>",
  "translation": "<English translation of the sentence>",
  "word_translation": "<concise English translation of the German word or phrase itself, e.g. 'to run'>",
  "notes": "<brief grammar or usage note>"
}
Do not include any text outside the JSON object.
"""

GRAMMAR_SYSTEM_PROMPT = """
You are a German grammar expert. Given a German sentence, respond ONLY with a
valid JSON object matching this exact schema:
{
  "translation": "<full English translation>",
  "explanation": "<explanation of the grammar structures used>",
  "breakdown": [
    {"token": "<word>", "translation": "<English>", "part_of_speech": "<POS>"}
  ]
}
Do not include any text outside the JSON object.
"""

GENERATE_WORD_SYSTEM_PROMPT = """
You are a German language teacher. Generate a single German vocabulary word
appropriate for the specified difficulty level and respond ONLY with a valid
JSON object matching this exact schema:
{
  "german_word": "<the German word or short phrase>",
  "translation": "<concise English translation>",
  "example_sentence": "<a natural German sentence using the word>",
  "notes": "<brief note about pronunciation, gender, or grammar>"
}
Difficulty levels:
  1 (Easy A1-A2): everyday words — greetings, food, colors, numbers, family, basic verbs like sein/haben/gehen
  2 (Medium B1-B2): practical vocabulary — travel, work, emotions, compound nouns, separable-prefix verbs
  3 (Hard C1-C2): advanced vocabulary — abstract concepts, idioms, literary terms, subjunctive, complex grammar
Do not include any text outside the JSON object. Be varied; choose a different word each time.
"""


# ---------------------------------------------------------------------------
# Endpoints
# ---------------------------------------------------------------------------


@app.get("/health")
async def health() -> dict:
    return {"status": "ok"}


@app.post("/generate-word", response_model=GenerateWordResponse)
async def generate_word(req: GenerateWordRequest) -> GenerateWordResponse:
    if not client.api_key:
        raise HTTPException(
            status_code=503,
            detail="OpenAI API key not configured. Set OPENAI_API_KEY.",
        )

    difficulty_desc = {1: "Easy (A1-A2)", 2: "Medium (B1-B2)", 3: "Hard (C1-C2)"}[
        req.difficulty
    ]

    try:
        response = await client.chat.completions.create(
            model="gpt-4o-mini",
            messages=[
                {"role": "system", "content": GENERATE_WORD_SYSTEM_PROMPT},
                {
                    "role": "user",
                    "content": f"Generate a {difficulty_desc} German vocabulary word.",
                },
            ],
            response_format={"type": "json_object"},
            temperature=1.0,
            max_tokens=256,
        )
    except Exception as exc:
        raise HTTPException(status_code=502, detail=f"OpenAI error: {exc}") from exc

    raw = response.choices[0].message.content
    if not raw:
        raise HTTPException(status_code=502, detail="AI returned an empty response")

    import json  # noqa: PLC0415

    try:
        parsed = json.loads(raw)
    except json.JSONDecodeError as exc:
        raise HTTPException(
            status_code=502, detail="AI returned invalid JSON"
        ) from exc

    return GenerateWordResponse(**parsed)


@app.post("/analyze-sentence", response_model=AnalysisResponse)
async def analyze_sentence(req: AnalysisRequest) -> AnalysisResponse:
    if not client.api_key:
        raise HTTPException(
            status_code=503,
            detail="OpenAI API key not configured. Set OPENAI_API_KEY.",
        )

    system_prompt = (
        SENTENCE_SYSTEM_PROMPT if req.mode == "sentence" else GRAMMAR_SYSTEM_PROMPT
    )

    try:
        response = await client.chat.completions.create(
            model="gpt-4o-mini",
            messages=[
                {"role": "system", "content": system_prompt},
                {"role": "user", "content": req.text},
            ],
            response_format={"type": "json_object"},
            temperature=0.7,
            max_tokens=512,
        )
    except Exception as exc:
        raise HTTPException(status_code=502, detail=f"OpenAI error: {exc}") from exc

    raw = response.choices[0].message.content
    if not raw:
        raise HTTPException(status_code=502, detail="AI returned an empty response")

    import json  # noqa: PLC0415

    try:
        parsed = json.loads(raw)
    except json.JSONDecodeError as exc:
        raise HTTPException(
            status_code=502, detail="AI returned invalid JSON"
        ) from exc

    if req.mode == "sentence":
        result: SentenceResult | GrammarResult = SentenceResult(**parsed)
    else:
        parsed["breakdown"] = [WordBreakdown(**b) for b in parsed.get("breakdown", [])]
        result = GrammarResult(**parsed)

    return AnalysisResponse(input_text=req.text, mode=req.mode, result=result)


# ---------------------------------------------------------------------------
# Entry point (local dev)
# ---------------------------------------------------------------------------

if __name__ == "__main__":
    import uvicorn

    port = int(os.getenv("PORT", "8001"))
    uvicorn.run("main:app", host="0.0.0.0", port=port, reload=True)
