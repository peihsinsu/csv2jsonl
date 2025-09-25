## 專案描述
csv2jsonl是一個指令列工具，可以將一個csv文件以jsonl的方式呈現，

## 專案記憶規則
必須主動呼叫 progress-recorder agent 來記錄重要決策、任務變更、完成事項等關鍵資訊到 progress.md
偵測到以下情況時 立即自動觸發 progress-recorder：
- 出現「決定使用／最終選擇／將採用」等決策語言
- 出現「必須／不能／要求」等約束語言
- 出現「完成了／實現了／修復了」等完成標識
- 出現「需要／應該／計劃」等新任務
當 progress.md 的 Notes/Done 條目過多（>30 條）影響閱讀時，應歸檔到 progress.archive.md

## 指令集
- record：使用 progress-recorder 執行增量合併任務
- archive：使用 progress-recorder 執行快照歸檔任務
- recap：閱讀 progress.md，回顧專案當前狀態（包括但不限於關鍵約束、待辦事項、完成進度等）
- doc: 檢查文件，確認功能已經完整描述文件中

## 目錄結構
- samples: 放置測試使用資料
- scripts: 相關shell腳本放置處
- docs: 文件、PRD放置處，有任何重構或新增功能，請更新PRD與相關文件